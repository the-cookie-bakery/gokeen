package session

import "gokeen/assets"
import "gokeen/engine/physics"
import "gokeen/game/components"
import "gokeen/levels"
import "testing"

func TestSession_PatchLevelPreservesActorsAndState(t *testing.T) {

	level := testLevel([]levels.EntitySpec{
		entity("spawn", "keen_spawn", [3]float32{0, 0, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("pickup_a", "pickup", [3]float32{4, 0, 0}, 0, levels.PickupProps{Item: "pizza"}),
	})
	level.ID = "patch_session"
	level.Style = "arena"
	level.Mode = levels.ModeCampaign
	level.Spawn.Position = levels.Vec3{0, 0, 0}
	level.Environment = levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}}
	sim, err := NewFromLevel(level, flatWorld(), Config{
		Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}},
	})
	if err != nil {
		t.Fatal(err)
	}
	human := sim.ActorByOwner(0)
	human.Health = 73
	pickup_entity := sim.LevelWorld().Entities["pickup_a"]
	pickup, _ := sim.ECS().Get[components.Pickup](pickup_entity)
	pickup.Collected = true
	_ = sim.ECS().Set(sim.LevelWorld().Entities["spawn"], components.Tags{Values: []string{"preserved"}})

	next := *level
	next.Entities = []levels.EntitySpec{
		entity("spawn", "keen_spawn", [3]float32{0, 0, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("moved_pickup", "pickup", [3]float32{7, 0, 0}, 0, levels.PickupProps{Item: "soda"}),
	}
	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	result, err := sim.PatchLevel(store, nil, levels.BuiltinRegistry(), &next)
	if err != nil {
		t.Fatal(err)
	}
	if result.Added != 1 || result.Removed != 1 {
		t.Fatalf("patch result = %+v", result)
	}
	if sim.ActorByOwner(0) != human || human.Health != 73 {
		t.Fatal("actor state was not preserved across live patch")
	}
	tags, ok := sim.ECS().Get[components.Tags](sim.LevelWorld().Entities["spawn"])
	if ok == false || tags.Has("preserved") == false {
		t.Fatal("unchanged entity components were not preserved")
	}
	if _, ok := sim.LevelWorld().Entities["pickup_a"]; ok == true {
		t.Fatal("removed entity still in world bindings")
	}
	if _, ok := sim.LevelWorld().Entities["moved_pickup"]; ok == false {
		t.Fatal("new entity missing after patch")
	}
	// Invalid patch must leave session untouched.
	bad := next
	bad.FormatVersion = 999
	if _, err := sim.PatchLevel(store, nil, levels.BuiltinRegistry(), &bad); err == nil {
		t.Fatal("invalid patch should be rejected")
	}
	if _, ok := sim.LevelWorld().Entities["moved_pickup"]; ok == false {
		t.Fatal("invalid patch corrupted entity bindings")
	}
	_ = physics.NewMesh(nil)

}
