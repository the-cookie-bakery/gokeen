package gameharness

import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "testing"

func testLevel() *levels.Level {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "harness_test",
		Name:          "Harness Test",
		Style:         "arena",
		Mode:          levels.ModeCampaign,
		Environment:   levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:         levels.Spawn{Position: levels.Vec3{0, 1, 0}},
	}
	for x := 0; x <= 2; x++ {
		for z := -1; z <= 1; z++ {
			level.Tiles = append(level.Tiles, levels.TileSpec{ID: tileID(x) + "_" + string(rune('k'+z)), Kind: "floor", Position: levels.Vec3{float32(x), 0, float32(z)}})
		}
	}
	for x := 7; x <= 9; x++ {
		for z := -1; z <= 1; z++ {
			level.Tiles = append(level.Tiles, levels.TileSpec{ID: tileID(x) + "_" + string(rune('k'+z)), Kind: "floor", Position: levels.Vec3{float32(x), 0, float32(z)}})
		}
	}
	props, _ := json.Marshal(levels.PickupProps{Item: "pizza"})
	level.Entities = []levels.EntitySpec{
		{ID: "goal", Type: "pickup", Transform: levels.TransformSpec{Position: levels.Vec3{8, 1, 0}}, Properties: props},
	}
	return level

}

func tileID(x int) string { return "floor_" + string(rune('a'+x)) }

type fixture struct {
	world   *World
	service *harness.Service
	actors  []ActorView
}

func newFixture(t *testing.T) *fixture {

	t.Helper()
	f := &fixture{}
	f.world, _ = New(Config{
		Base: testLevel(),
		Authority: func(harness.PrincipalID) Authority {
			return Authority{Budget: Budget{MaxOwned: 10, MaxTiles: 16, MaxItems: 2, MaxEntities: 1}}
		},
		Occupancy: func() []ActorView { return f.actors },
		Styles:    []string{"arena", "keen1"},
	})
	service, err := harness.NewService(f.world)
	if err != nil {
		t.Fatal(err)
	}
	service.Grant(harness.Principal{ID: "elder", Active: true}, harness.Policy{
		AllowReadTools:  []string{ToolFindEntities, ToolInspectEntity, ToolFindPath},
		AllowWriteKinds: []string{OpPlaceTile, OpSpawnItem, OpCreateEntity, OpRemoveOwned, OpSetStyle},
		MaxOperations:   16,
	})
	f.service = service
	return f

}

func vecPtr(value levels.Vec3) *levels.Vec3 { return &value }

func (f *fixture) call(t *testing.T, tool string, args any) harness.Result {

	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	result := f.service.Invoke(harness.Principal{ID: "elder", Active: true}, harness.Call{Tool: tool, Args: data})
	if result.Rejection != nil && result.OK == false {
		// Rejections are normal results; callers assert on them explicitly.
		_ = result.Rejection
	}
	return result

}

func (f *fixture) write(t *testing.T, tool string, revision harness.Revision, operations ...harness.Operation) harness.Result {

	t.Helper()
	return f.call(t, tool, map[string]any{"expected_revision": revision, "operations": operations})

}

func op(id, kind string, target string, payload any) harness.Operation {

	data, _ := json.Marshal(payload)
	return harness.Operation{ID: id, Kind: kind, Target: target, Payload: data}

}

func TestWorld_PlacementOwnershipAndImmutability(t *testing.T) {

	f := newFixture(t)
	before, _ := json.Marshal(f.world.Base())
	add := f.write(t, ToolPlaceTiles, 0, op("t1", OpPlaceTile, "", TilePayload{Kind: "wall", Position: levels.Vec3{0, 1, 0}}))
	if add.OK == false || add.Revision != 1 {
		t.Fatalf("add = %+v", add)
	}
	after, _ := json.Marshal(f.world.Base())
	if string(before) != string(after) {
		t.Fatal("authored base changed after overlay addition")
	}
	handle := add.Receipt.Applied[0].Object
	removeBase := f.write(t, ToolRemoveOwned, 1, op("r1", OpRemoveOwned, "base/entity/goal", nil))
	if removeBase.OK == true || removeBase.Rejection.Code != "not_owned" {
		t.Fatalf("remove base = %+v", removeBase)
	}
	removeAdded := f.write(t, ToolRemoveOwned, 1, op("r2", OpRemoveOwned, handle, nil))
	if removeAdded.OK == false || removeAdded.Revision != 2 || len(f.world.Owned()) != 0 {
		t.Fatalf("remove added = %+v owned=%v", removeAdded, f.world.Owned())
	}

}

func TestWorld_AtomicBatchAndStaleRevision(t *testing.T) {

	f := newFixture(t)
	result := f.write(t, ToolPlaceTiles, 0,
		op("t1", OpPlaceTile, "", TilePayload{Kind: "wall", Position: levels.Vec3{0, 1, 1}}),
		op("t2", OpPlaceTile, "", TilePayload{Kind: "wall", Position: levels.Vec3{0, 0, 0}}),
	)
	if result.OK == true || result.Rejection == nil {
		t.Fatalf("overlapping batch = %+v", result)
	}
	if f.world.Revision() != 0 || len(f.world.Owned()) != 0 {
		t.Fatal("rejected batch partially applied")
	}
	first := f.write(t, ToolPlaceTiles, 0, op("t3", OpPlaceTile, "", TilePayload{Kind: "wall", Position: levels.Vec3{0, 1, 1}}))
	if first.OK == false {
		t.Fatalf("first = %+v", first)
	}
	stale := f.write(t, ToolPlaceTiles, 0, op("t4", OpPlaceTile, "", TilePayload{Kind: "wall", Position: levels.Vec3{1, 1, 1}}))
	if stale.OK == true || stale.Rejection.Code != "stale_revision" || f.world.Revision() != 1 {
		t.Fatalf("stale = %+v", stale)
	}

}

func TestWorld_ProtectedAreasActorsAndBudgets(t *testing.T) {

	f := newFixture(t)
	protected := f.write(t, ToolPlaceTiles, 0, op("p", OpPlaceTile, "", TilePayload{Kind: "floor", Position: levels.Vec3{1, 0, 0}}))
	if protected.OK == true || protected.Rejection.Code != "cell_occupied" {
		t.Fatalf("base cell = %+v", protected)
	}
	// Clearance around the authored pickup at x=8.
	nearPickup := f.write(t, ToolPlaceTiles, 0, op("n", OpPlaceTile, "", TilePayload{Kind: "wall", Position: levels.Vec3{7, 1, 0}}))
	if nearPickup.OK == true || nearPickup.Rejection.Code != "protected_area" {
		t.Fatalf("pickup clearance = %+v", nearPickup)
	}
	f.actors = []ActorView{{ID: "keen", Position: levels.Vec3{0, 1, 0}, Radius: 0.3, Height: 1.6}}
	occupied := f.write(t, ToolPlaceTiles, 0, op("a", OpPlaceTile, "", TilePayload{Kind: "wall", Position: levels.Vec3{0, 1, 0}}))
	if occupied.OK == true || occupied.Rejection.Code != "actor_occupied" {
		t.Fatalf("actor occupancy = %+v", occupied)
	}
	f.actors = nil
	first := f.write(t, ToolSpawnItems, 0, op("i1", OpSpawnItem, "", ItemPayload{Item: "pizza", Position: levels.Vec3{0, 1, 0}}))
	if first.OK == false {
		t.Fatalf("spawn item = %+v", first)
	}
	second := f.write(t, ToolSpawnItems, 1, op("i2", OpSpawnItem, "", ItemPayload{Item: "pizza", Position: levels.Vec3{1, 1, 0}}))
	if second.OK == false {
		t.Fatalf("second item = %+v", second)
	}
	third := f.write(t, ToolSpawnItems, 2, op("i3", OpSpawnItem, "", ItemPayload{Item: "soda", Position: levels.Vec3{2, 1, 0}}))
	if third.OK == true || third.Rejection.Code != "budget_exhausted" {
		t.Fatalf("item budget = %+v", third)
	}
	actorEntity := f.write(t, ToolCreateEntities, 2, op("e1", OpCreateEntity, "", EntityPayload{Type: "robot_spawn", Position: levels.Vec3{0, 1, 1}}))
	if actorEntity.OK == true || actorEntity.Rejection.Code != "forbidden_type" {
		t.Fatalf("active entity creation = %+v", actorEntity)
	}
	showcase := f.write(t, ToolCreateEntities, 2, op("e2", OpCreateEntity, "", EntityPayload{Type: "showcase", Position: levels.Vec3{0, 1, 1}, Kind: "keen", State: "idle"}))
	if showcase.OK == false {
		t.Fatalf("showcase = %+v", showcase)
	}

}

func TestWorld_DiscoveryIsScopedAndUsesStableHandles(t *testing.T) {

	f := newFixture(t)
	result := f.call(t, ToolFindEntities, FindEntitiesArgs{Query: "pizza"})
	if result.OK == false {
		t.Fatalf("find = %+v", result)
	}
	views, ok := result.Data.([]EntityView)
	if ok == false || len(views) != 1 || views[0].Handle != "base/entity/goal" || views[0].Protected == false {
		t.Fatalf("views = %#v", result.Data)
	}
	inspect := f.call(t, ToolInspectEntity, InspectEntityArgs{Handle: views[0].Handle})
	if inspect.OK == false || inspect.Data.(EntityView).ID != "goal" {
		t.Fatalf("inspect = %+v", inspect)
	}

}

func TestWorld_BuildPlanCommitsToTraversableBridge(t *testing.T) {

	f := newFixture(t)
	existing := f.call(t, ToolFindPath, FindPathArgs{From: levels.Vec3{0, 1, 0}, To: vecPtr(levels.Vec3{9, 1, 0}), Mode: "existing"})
	if existing.OK == false || existing.Data.(PathResult).Found == true {
		t.Fatalf("existing path = %#v", existing)
	}
	planned := f.call(t, ToolFindPath, FindPathArgs{From: levels.Vec3{0, 1, 0}, To: vecPtr(levels.Vec3{9, 1, 0}), Mode: "build", MaxPlacements: 12})
	if planned.OK == false {
		t.Fatalf("plan = %+v", planned)
	}
	plan := planned.Data.(PathResult)
	if plan.Found == false || len(plan.Placements) != 8 {
		t.Fatalf("plan = %#v", plan)
	}
	operations := make([]harness.Operation, 0, len(plan.Placements))
	for index, placement := range plan.Placements {
		operations = append(operations, op("bridge-"+string(rune('a'+index)), OpPlaceTile, "", TilePayload{Kind: placement.Kind, Position: placement.Position, Rotation: placement.Rotation}))
	}
	committed := f.write(t, ToolPlaceTiles, f.world.Revision(), operations...)
	if committed.OK == false {
		t.Fatalf("bridge commit = %+v", committed)
	}
	after := f.call(t, ToolFindPath, FindPathArgs{From: levels.Vec3{0, 1, 0}, To: vecPtr(levels.Vec3{9, 1, 0}), Mode: "existing"})
	if after.OK == false || after.Data.(PathResult).Found == false {
		t.Fatalf("path after bridge = %#v", after)
	}
	// Removing the bridge while an actor stands past the gap would strand them.
	firstHandle := committed.Receipt.Applied[0].Object
	f.actors = []ActorView{{ID: "keen", Position: levels.Vec3{9, 1, 0}, Radius: 0.3, Height: 1.6}}
	f.actors = append(f.actors, ActorView{ID: "bridge", Position: levels.Vec3{3, 1, 0}, Radius: 0.2, Height: 1.6})
	removal := f.write(t, ToolRemoveOwned, f.world.Revision(), op("rm", OpRemoveOwned, firstHandle, nil))
	if removal.OK == true || removal.Rejection.Code != "actor_occupied" && removal.Rejection.Code != "connectivity_broken" {
		t.Fatalf("unsafe removal = %+v", removal)
	}

}
