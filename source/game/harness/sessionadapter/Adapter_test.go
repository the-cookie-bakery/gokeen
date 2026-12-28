package sessionadapter

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/game/components"
import gameharness "gokeen/game/harness"
import "gokeen/game/harness/elderagent"
import "gokeen/game/harness/testdriver"
import "gokeen/game/session"
import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "fmt"
import "math"
import "testing"

func adapterLevel() *levels.Level {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "adapter_test", Name: "Adapter Test",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 1, 0}},
	}
	for x := 0; x <= 2; x++ {
		for z := -1; z <= 1; z++ {
			level.Tiles = append(level.Tiles, levels.TileSpec{ID: fmt.Sprintf("floor_l_%d_%d", x, z), Kind: "floor", Position: levels.Vec3{float32(x), 0, float32(z)}})
		}
	}
	for x := 7; x <= 9; x++ {
		for z := -1; z <= 1; z++ {
			level.Tiles = append(level.Tiles, levels.TileSpec{ID: fmt.Sprintf("floor_r_%d_%d", x, z), Kind: "floor", Position: levels.Vec3{float32(x), 0, float32(z)}})
		}
	}
	level.Entities = []levels.EntitySpec{
		{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 1, 0}}, Properties: json.RawMessage(`{"slot":1}`)},
	}
	return level

}

func newAdapter(t *testing.T) (*Adapter, *session.Session) {

	t.Helper()
	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	level := adapterLevel()
	mesh, err := session.WorldFromLevel(store, level)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := session.NewFromLevel(level, mesh, session.Config{Players: []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := New(Config{
		Session: sim, Store: store, Base: level, Principal: "elder",
		Authority: gameharness.Authority{
			Region: &gameharness.Box{Min: [3]float32{-10, -10, -10}, Max: [3]float32{20, 20, 10}},
			Budget: gameharness.Budget{MaxTiles: 16, MaxItems: 2},
		},
		Policy: harness.Policy{
			AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolFindPath},
			AllowWriteKinds: []string{gameharness.OpPlaceTile, gameharness.OpSpawnItem, gameharness.OpRemoveOwned},
			MaxOperations:   16,
		},
		Styles: []string{"arena", "keen1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return adapter, sim

}

func invoke(t *testing.T, adapter *Adapter, tool string, args any) harness.Result {

	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return adapter.Service().Invoke(harness.Principal{ID: "elder", Active: true}, harness.Call{Tool: tool, Args: data})

}

func TestAdapter_LiveAddPreservesActorAndUsesComponents(t *testing.T) {

	adapter, sim := newAdapter(t)
	human := sim.ActorByOwner(0)
	revision := adapter.World().Revision()
	args := map[string]any{
		"expected_revision": revision,
		"operations": []map[string]any{
			{"id": "t1", "kind": gameharness.OpPlaceTile, "payload": map[string]any{"kind": "floor", "position": []float32{3, 0, 0}}},
			{"id": "i1", "kind": gameharness.OpSpawnItem, "payload": map[string]any{"item": "pizza", "position": []float32{2, 1, 0}}},
		},
	}
	result := invoke(t, adapter, gameharness.ToolSpawnItems, args)
	if result.OK == false {
		t.Fatalf("transaction rejected: %+v", result)
	}
	if sim.ActorByOwner(0) != human {
		t.Fatal("live transaction replaced the human actor")
	}
	if sim.LevelWorld().Level == nil || len(sim.LevelWorld().Level.Tiles) != 19 {
		t.Fatalf("effective tiles = %d", len(sim.LevelWorld().Level.Tiles))
	}
	foundPickup := false
	for _, entity := range sim.LevelWorld().Entities {
		if _, ok := sim.ECS().Get[components.Pickup](entity); ok == true {
			foundPickup = true
		}
	}
	if foundPickup == false {
		t.Fatal("harness-created pickup was not registered as a pickup component")
	}
	// The authored level must remain untouched.
	base := adapter.World().Base()
	if len(base.Tiles) != 18 || len(base.Entities) != 1 {
		t.Fatalf("authored base changed: tiles=%d entities=%d", len(base.Tiles), len(base.Entities))
	}
	// Removal restores the authored level.
	handle := result.Receipt.Applied[0].Object
	remove := invoke(t, adapter, gameharness.ToolRemoveOwned, map[string]any{
		"expected_revision": result.Revision,
		"operations":        []map[string]any{{"id": "r1", "kind": gameharness.OpRemoveOwned, "target": handle}},
	})
	if remove.OK == false {
		t.Fatalf("remove = %+v", remove)
	}
	if len(sim.LevelWorld().Level.Tiles) != 18 {
		t.Fatalf("tile removal did not reach session: %d", len(sim.LevelWorld().Level.Tiles))
	}

}

func TestAdapter_ResetRestoresAuthoredWorld(t *testing.T) {

	adapter, sim := newAdapter(t)
	result := invoke(t, adapter, gameharness.ToolPlaceTiles, map[string]any{
		"expected_revision": 0,
		"operations":        []map[string]any{{"id": "t1", "kind": gameharness.OpPlaceTile, "payload": map[string]any{"kind": "floor", "position": []float32{3, 0, 0}}}},
	})
	if result.OK == false {
		t.Fatalf("place = %+v", result)
	}
	if len(sim.LevelWorld().Level.Tiles) != 19 {
		t.Fatal("tile did not reach live session")
	}
	if err := adapter.Reset(); err != nil {
		t.Fatal(err)
	}
	if len(sim.LevelWorld().Level.Tiles) != 18 || len(adapter.World().Owned()) != 0 {
		t.Fatalf("reset left overlay content: tiles=%d owned=%d", len(sim.LevelWorld().Level.Tiles), len(adapter.World().Owned()))
	}
	if adapter.World().Revision() != 2 {
		t.Fatalf("reset revision = %d", adapter.World().Revision())
	}

}

func TestAdapter_RejectsOccupiedCellBeforeSessionChanges(t *testing.T) {

	adapter, sim := newAdapter(t)
	human := sim.ActorByOwner(0)
	human.Position = maths.V3(3, 1, 0)
	result := invoke(t, adapter, gameharness.ToolPlaceTiles, map[string]any{
		"expected_revision": 0,
		"operations":        []map[string]any{{"id": "t1", "kind": gameharness.OpPlaceTile, "payload": map[string]any{"kind": "wall", "position": []float32{3, 1, 0}}}},
	})
	if result.OK == true || result.Rejection == nil || result.Rejection.Code != "actor_occupied" {
		t.Fatalf("occupied cell = %+v", result)
	}
	if len(sim.LevelWorld().Level.Tiles) != 18 || adapter.World().Revision() != 0 {
		t.Fatal("rejected placement changed the session")
	}

}

func TestAdapter_TestLevelRandomDriverEndToEnd(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	registry := levels.BuiltinRegistry()
	level, err := levels.LoadEmbedded("vorticon_elder_test", levels.StoreResolver{Store: store}, registry)
	if err != nil {
		t.Fatal(err)
	}
	baseTiles := len(level.Tiles)
	mesh, err := session.WorldFromLevel(store, level)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := session.NewFromLevel(level, mesh, session.Config{Players: []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := New(Config{
		Session: sim, Store: store, Base: level, Principal: "elder",
		Authority: gameharness.Authority{
			Region: &gameharness.Box{Min: [3]float32{-2, -2, -5}, Max: [3]float32{14, 10, 8}},
			Budget: gameharness.Budget{MaxOwned: 40, MaxTiles: 30, MaxItems: 10, MaxEntities: 4},
		},
		Policy: harness.Policy{
			AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolInspectEntity, gameharness.ToolFindPath},
			AllowWriteKinds: []string{gameharness.OpPlaceTile, gameharness.OpCreateEntity, gameharness.OpSpawnItem, gameharness.OpSetStyle, gameharness.OpRemoveOwned},
			MaxOperations:   16,
		},
		Styles: []string{"arena", "keen1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	driver, err := testdriver.New(testdriver.Config{
		Service: adapter.Service(), Principal: harness.Principal{ID: "elder", Active: true},
		Seed: 42, Stress: true, Anchor: [3]int{2, 1, 1}, Target: [3]int{10, 1, 1}, Radius: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	accepted, rejected, maxOwned := 0, 0, 0
	acceptedKinds := map[testdriver.StepKind]int{}
	for i := 0; i < 50; i++ {

		report := driver.Step()
		if report.Result.OK == true {

			accepted++
			acceptedKinds[report.Kind]++

		} else if report.Result.Rejection != nil {
			rejected++
		} else {
			t.Fatalf("step %d returned neither success nor rejection: %+v", i, report)
		}
		if len(adapter.World().Owned()) > maxOwned {
			maxOwned = len(adapter.World().Owned())
		}

	}
	if accepted < 5 || rejected < 2 {
		t.Fatalf("driver coverage too low: accepted=%d rejected=%d kinds=%v", accepted, rejected, acceptedKinds)
	}
	if len(adapter.World().Base().Tiles) != baseTiles {
		t.Fatal("random driver changed authored base tiles")
	}
	if maxOwned == 0 || len(acceptedKinds) == 0 {
		t.Fatalf("random driver never installed an overlay object: maxOwned=%d kinds=%v", maxOwned, acceptedKinds)
	}
	if err := adapter.Reset(); err != nil {
		t.Fatal(err)
	}
	if len(sim.LevelWorld().Level.Tiles) != baseTiles || len(adapter.World().Owned()) != 0 {
		t.Fatalf("reset did not restore test level: tiles=%d owned=%d", len(sim.LevelWorld().Level.Tiles), len(adapter.World().Owned()))
	}

}

func TestAdapter_ElderConjuresThroughHarnessTransactions(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	registry := levels.BuiltinRegistry()
	level, err := levels.LoadEmbedded("vorticon_elder_test", levels.StoreResolver{Store: store}, registry)
	if err != nil {
		t.Fatal(err)
	}
	mesh, err := session.WorldFromLevel(store, level)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := session.NewFromLevel(level, mesh, session.Config{Players: []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := New(Config{
		Session: sim, Store: store, Base: level, Principal: "elder",
		Authority: gameharness.Authority{
			Region: &gameharness.Box{Min: [3]float32{-2, -2, -8}, Max: [3]float32{14, 12, 8}},
			Budget: gameharness.Budget{MaxOwned: 24, MaxTiles: 12, MaxItems: 4, MaxEntities: 2},
		},
		Policy: harness.Policy{
			AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolFindPath},
			AllowWriteKinds: []string{gameharness.OpPlaceTile, gameharness.OpSpawnItem, gameharness.OpSetStyle, gameharness.OpRemoveOwned},
			MaxOperations:   8,
		},
		Styles: []string{"arena", "keen1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	sim.SetElderConjurer(adapter)
	conjured := 0
	for tick := 0; tick < 120*40; tick++ {
		for _, event := range sim.Step(1.0 / 120.0) {
			if event.Type == session.EventElderConjure {
				conjured++
			}
		}
	}
	owned := len(adapter.World().Owned())
	if conjured == 0 || conjured > 4 || owned != conjured {
		t.Fatalf("conjured pickups should persist within the item budget: conjured=%d owned=%d", conjured, owned)
	}
	// Reset is administrative and removes the conjured pickups from the session.
	if err := adapter.Reset(); err != nil {
		t.Fatal(err)
	}
	if len(adapter.World().Owned()) != 0 {
		t.Fatalf("reset left owned objects: %v", adapter.World().Owned())
	}

}

func TestAdapter_CompletedEditsSurviveElderDeath(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	registry := levels.BuiltinRegistry()
	level, err := levels.LoadEmbedded("vorticon_elder_test", levels.StoreResolver{Store: store}, registry)
	if err != nil {
		t.Fatal(err)
	}
	mesh, err := session.WorldFromLevel(store, level)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := session.NewFromLevel(level, mesh, session.Config{Players: []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := New(Config{
		Session: sim, Store: store, Base: level, Principal: "elder",
		Authority: gameharness.Authority{
			Region: &gameharness.Box{Min: [3]float32{-2, -2, -8}, Max: [3]float32{14, 12, 8}},
			Budget: gameharness.Budget{MaxOwned: 24, MaxTiles: 12, MaxItems: 4, MaxEntities: 2},
		},
		Policy: harness.Policy{
			AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolFindPath},
			AllowWriteKinds: []string{gameharness.OpPlaceTile, gameharness.OpSpawnItem, gameharness.OpSetStyle, gameharness.OpRemoveOwned},
			MaxOperations:   8,
		},
		Styles: []string{"arena", "keen1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	sim.SetElderConjurer(adapter)
	var human, elder *session.Actor
	for _, actor := range sim.Actors() {
		switch actor.Kind {

		case session.KindKeen:
			human = actor

		case session.KindVorticonElder:
			elder = actor

		}
	}
	if human == nil || elder == nil {
		t.Fatal("missing Keen or Elder")
	}
	human.SpawnProtection = 0
	elder.SpawnProtection = 0
	for tick := 0; tick < 120*12 && len(adapter.World().Owned()) == 0; tick++ {
		sim.Step(1.0 / 120.0)
	}
	before := len(adapter.World().Owned())
	if before == 0 {
		t.Fatal("elder did not conjure before being attacked")
	}
	for tick := 0; tick < 120*10 && elder.Alive; tick++ {

		human.SpawnProtection = 0
		delta := elder.Center().Sub(human.Eye())
		if delta.LengthSquared() > 1e-6 {
			sim.SetCommand(0, session.Command{
				Yaw:   float32(math.Atan2(float64(delta.X), float64(-delta.Z))),
				Pitch: float32(math.Asin(float64(delta.Y / delta.Length()))),
				Fire:  true,
			})
		}
		sim.Step(1.0 / 120.0)

	}
	if elder.Alive == true {
		t.Fatalf("elder survived sustained fire: health=%d", elder.Health)
	}
	afterDeath := len(adapter.World().Owned())
	if afterDeath != before {
		t.Fatalf("death rolled back completed edits: before=%d after=%d", before, afterDeath)
	}
	// Pending conjure work is cancelled while completed overlay objects stay.
	for tick := 0; tick < 120*3; tick++ {
		sim.Step(1.0 / 120.0)
	}
	if len(adapter.World().Owned()) != afterDeath {
		t.Fatal("dead elder changed the overlay")
	}

}

func TestAdapter_PlannedBridgeIsWalkedByLiveKeen(t *testing.T) {

	adapter, sim := newAdapter(t)
	query, _ := json.Marshal(gameharness.FindPathArgs{From: levels.Vec3{1, 1, 0}, To: &levels.Vec3{8, 1, 0}, Mode: "build", MaxPlacements: 12})
	planned := adapter.Service().Invoke(harness.Principal{ID: "elder", Active: true}, harness.Call{Tool: gameharness.ToolFindPath, Args: query})
	if planned.OK == false {
		t.Fatalf("plan rejected: %+v", planned)
	}
	plan := planned.Data.(gameharness.PathResult)
	if plan.Found == false || len(plan.Placements) < 8 || len(plan.Placements) > 12 {
		t.Fatalf("unexpected bridge plan: %+v", plan)
	}
	operations := make([]map[string]any, 0, len(plan.Placements))
	for i, placement := range plan.Placements {
		operations = append(operations, map[string]any{
			"id": "bridge-" + string(rune('a'+i)), "kind": gameharness.OpPlaceTile,
			"payload": map[string]any{"kind": placement.Kind, "position": placement.Position},
		})
	}
	args, _ := json.Marshal(map[string]any{"expected_revision": planned.Revision, "operations": operations})
	committed := adapter.Service().Invoke(harness.Principal{ID: "elder", Active: true}, harness.Call{Tool: gameharness.ToolPlaceTiles, Args: args})
	if committed.OK == false {
		t.Fatalf("bridge commit rejected: %+v", committed)
	}
	human := sim.ActorByOwner(0)
	human.Position = maths.V3(1, 1, 0)
	human.Velocity = maths.V3(0, 0, 0)
	stepIndex := 0
	for tick := 0; tick < 120*8 && stepIndex < len(plan.Steps); tick++ {

		step := plan.Steps[stepIndex]
		target := maths.V3(step.To[0], step.To[1], step.To[2])
		delta := target.Sub(human.Position)
		horizontal := float32(math.Hypot(float64(delta.X), float64(delta.Z)))
		if horizontal < 0.22 && math.Abs(float64(delta.Y)) < 0.65 {

			stepIndex++
			continue

		}
		cmd := session.Command{
			Yaw:     float32(math.Atan2(float64(delta.X), float64(-delta.Z))),
			Forward: 0.4,
		}
		if step.Action == "jump" && human.Grounded {
			cmd.Jump = true
		}
		sim.SetCommand(0, cmd)
		sim.Step(1.0 / 120.0)
		if human.Position.Y < -0.5 {
			t.Fatalf("Keen fell while following planned step %d (%s -> %v): pos=%v", stepIndex, step.Action, step.To, human.Position)
		}

	}
	if stepIndex < len(plan.Steps) || human.Position.X < 7.5 {
		t.Fatalf("Keen did not finish planned bridge: step %d/%d pos=%v", stepIndex, len(plan.Steps), human.Position)
	}

}

func TestAdapter_ElderAgentCreatesTileItemAndEntityEndToEnd(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	registry := levels.BuiltinRegistry()
	level, err := levels.LoadEmbedded("vorticon_elder_test", levels.StoreResolver{Store: store}, registry)
	if err != nil {
		t.Fatal(err)
	}
	baseTiles, baseEntities := len(level.Tiles), len(level.Entities)
	mesh, err := session.WorldFromLevel(store, level)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := session.NewFromLevel(level, mesh, session.Config{Players: []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := New(Config{
		Session: sim, Store: store, Base: level, Principal: "elder",
		AuthorityProvider: func(harness.PrincipalID) gameharness.Authority {

			var elder *session.Actor
			for _, actor := range sim.Actors() {
				if actor != nil && actor.Kind == session.KindVorticonElder {

					elder = actor
					break

				}
			}
			if elder == nil {
				return gameharness.Authority{}
			}
			return gameharness.Authority{
				Region: &gameharness.Box{
					Min: [3]float32{elder.Position.X - 8, elder.Position.Y - 4, elder.Position.Z - 8},
					Max: [3]float32{elder.Position.X + 8, elder.Position.Y + 8, elder.Position.Z + 8},
				},
				Budget: gameharness.Budget{MaxOwned: 32, MaxTiles: 16, MaxItems: 4, MaxEntities: 4},
			}

		},
		Policy: harness.Policy{
			Name:            "elder-test-brain",
			AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolInspectEntity, gameharness.ToolFindPath},
			AllowWriteKinds: []string{gameharness.OpPlaceTile, gameharness.OpCreateEntity, gameharness.OpSpawnItem, gameharness.OpRemoveOwned},
			MaxOperations:   16,
		},
		Styles: []string{"arena", "keen1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	brain := elderagent.NewScriptedBrain(elderagent.ScriptedConfig{
		From: levels.Vec3{2, 1, 1}, To: levels.Vec3{10, 1, 1},
		Item: "pizza", EntityPosition: levels.Vec3{4, 1, -3},
		ShowcaseKind: "yorp", ShowcaseState: "idle", MaxPlacements: 16,
	})
	principal := harness.Principal{ID: "elder", Active: true}
	agent, err := elderagent.New(adapter.Service(), principal, sim, brain)
	if err != nil {
		t.Fatal(err)
	}
	// The test body performs no harness writes. The Elder agent originates them
	// from the host loop after each fixed simulation step. Each write is staged
	// behind a three-second shimmer delay; nothing exists in the world until the
	// corresponding fade-in completes.
	shimmerCalls, shimmerCells := 0, 0
	firstShimmer := float32(-1)
	agent.SetCommitDelay(3.0)
	agent.SetShimmerCallback(func(previews []elderagent.ShimmerPreview, duration float32) {

		shimmerCalls++
		shimmerCells += len(previews)
		if firstShimmer < 0 {
			firstShimmer = sim.Time()
		}
		if duration != 3.0 {
			t.Fatalf("shimmer duration = %v, want 3.0", duration)
		}

	})
	for tick := 0; tick < 120*20 && agent.Done() == false; tick++ {

		sim.Step(1.0 / 120.0)
		agent.Update()
		if firstShimmer >= 0 && sim.Time() < firstShimmer+2.9 && len(adapter.World().Owned()) != 0 {
			t.Fatalf("overlay object committed before shimmer finished: t=%.3f first=%.3f", sim.Time(), firstShimmer)
		}

	}
	if shimmerCalls != 3 || shimmerCells == 0 {
		t.Fatalf("shimmer staging mismatch: calls=%d cells=%d", shimmerCalls, shimmerCells)
	}
	if agent.Err() != nil {
		t.Fatalf("elder agent failed: %v (last rejection %q)", agent.Err(), brain.LastRejection())
	}
	results := agent.Results()
	if len(results) != 3 {
		t.Fatalf("elder write results = %d, want 3: %+v", len(results), results)
	}
	counts := map[string]int{}
	var itemHandle, entityHandle string
	var tileHandle string
	for _, result := range results {

		if result.OK == false || result.Receipt == nil {
			t.Fatalf("elder transaction failed: %+v", result)
		}
		for _, applied := range result.Receipt.Applied {

			counts[applied.Kind]++
			switch applied.Kind {

			case gameharness.OpPlaceTile:
				tileHandle = applied.Object

			case gameharness.OpSpawnItem:
				itemHandle = applied.Object

			case gameharness.OpCreateEntity:
				entityHandle = applied.Object

			}

		}

	}
	if counts[gameharness.OpPlaceTile] < 8 || counts[gameharness.OpSpawnItem] != 1 || counts[gameharness.OpCreateEntity] != 1 {
		t.Fatalf("unexpected applied operation counts: %v", counts)
	}
	// Only the three agent transactions are writes in the audit log.
	writes := 0
	for _, record := range adapter.Service().Audit() {
		if record.Write == true {

			writes++
			if record.Principal != principal.ID || record.OK == false {
				t.Fatalf("unexpected audit write: %+v", record)
			}

		}
	}
	if writes != 3 {
		t.Fatalf("audit writes = %d, want exactly the three Elder transactions", writes)
	}
	base := adapter.World().Base()
	if len(base.Tiles) != baseTiles || len(base.Entities) != baseEntities {
		t.Fatalf("authored base changed: tiles=%d/%d entities=%d/%d", len(base.Tiles), baseTiles, len(base.Entities), baseEntities)
	}
	effective := adapter.World().Effective()
	foundTile, foundItem, foundEntity := false, false, false
	var addedTilePosition levels.Vec3
	for _, tile := range effective.Tiles {
		if tile.ID == "hx_"+tileHandle {

			foundTile = true
			addedTilePosition = tile.Position

		}
	}
	for _, entity := range effective.Entities {

		if entity.ID == "hx_"+itemHandle {
			foundItem = true
		}
		if entity.ID == "hx_"+entityHandle {
			foundEntity = true
		}

	}
	if foundTile == false || foundItem == false || foundEntity == false {
		t.Fatalf("effective level missing additions: tile=%v item=%v entity=%v", foundTile, foundItem, foundEntity)
	}
	itemEntity, itemBound := sim.LevelWorld().Entities["hx_"+itemHandle]
	showcaseEntity, showcaseBound := sim.LevelWorld().Entities["hx_"+entityHandle]
	if itemBound == false || showcaseBound == false {
		t.Fatalf("live level bindings missing: item=%v showcase=%v", itemBound, showcaseBound)
	}
	if _, ok := sim.ECS().Get[components.Pickup](itemEntity); ok == false {
		t.Fatal("agent-created pickup has no Pickup component")
	}
	if _, ok := sim.ECS().Get[components.Transform](showcaseEntity); ok == false {
		t.Fatal("agent-created showcase has no Transform component")
	}
	// Tile collision is live: a downward ray from above the added floor hits it.
	ray := maths.NewRay(maths.V3(addedTilePosition[0]+0.5, addedTilePosition[1]+2.0, addedTilePosition[2]+0.5), maths.V3(0, -1, 0))
	hit, blocked := sim.World.Raycast(ray, 2.5)
	if blocked == false || hit.Point.Y < 0.8 || hit.Point.Y > 1.2 {
		t.Fatalf("added tile is not active in live collision: hit=%v blocked=%v", hit.Point, blocked)
	}
	// The pickup is a real trigger: moving Keen onto the added bridge floor
	// collects it during the ordinary trigger system pass.
	itemPosition, ok := brain.ItemPosition()
	if ok == false {
		t.Fatal("brain did not record the computed item position")
	}
	human := sim.ActorByOwner(0)
	human.Position = maths.V3(itemPosition[0], itemPosition[1], itemPosition[2])
	human.Velocity = maths.V3(0, 0, 0)
	for tick := 0; tick < 4; tick++ {
		sim.Step(1.0 / 120.0)
	}
	pickup, _ := sim.ECS().Get[components.Pickup](itemEntity)
	if pickup == nil || pickup.Collected == false {
		t.Fatalf("agent-created pickup was not collected: %+v", pickup)
	}
	var elder *session.Actor
	for _, actor := range sim.Actors() {
		if actor != nil && actor.ID == agent.ActorID() {
			elder = actor
		}
	}
	if elder == nil || elder.Alive == false || elder.Position.Y < 0.5 {
		t.Fatalf("elder did not remain alive on supported ground: %+v", elder)
	}
	// Administrative reset removes all three additions and restores the base.
	if err := adapter.Reset(); err != nil {
		t.Fatal(err)
	}
	if len(sim.LevelWorld().Level.Tiles) != baseTiles || len(sim.LevelWorld().Level.Entities) != baseEntities || len(adapter.World().Owned()) != 0 {
		t.Fatalf("reset did not restore authored world: tiles=%d/%d entities=%d/%d owned=%d",
			len(sim.LevelWorld().Level.Tiles), baseTiles, len(sim.LevelWorld().Level.Entities), baseEntities, len(adapter.World().Owned()))
	}

}
