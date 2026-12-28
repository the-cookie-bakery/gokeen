package sessionadapter

import (
	"testing"

	"gokeen/assets"
	maths "gokeen/engine/mathematics"
	"gokeen/game/components"
	gameharness "gokeen/game/harness"
	"gokeen/game/harness/elderagent"
	"gokeen/game/session"
	"gokeen/harness"
	"gokeen/levels"
)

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
		if record.Write {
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
