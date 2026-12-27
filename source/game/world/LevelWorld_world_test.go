package world_test

import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/engine/script"
import "gokeen/game/components"
import "gokeen/game/session"
import "gokeen/game/world"
import "gokeen/levels"
import "encoding/json"
import "testing"

func TestBuildEntities_SpawnsPrefabsAndScripts(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "test",
		Name:          "Test",
		Style:         "test",
		Mode:          levels.ModeCoop,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{1, 0, 2}}},
			{ID: "pickup_a", Type: "pickup", Transform: levels.TransformSpec{Position: levels.Vec3{3, 1, 2}}, Properties: json.RawMessage(`{"item":"pizza"}`), Script: "spin"},
		},
		Scripts: []levels.ScriptSpec{
			{ID: "spin", Module: json.RawMessage(`{"id":"spin","rules":[{"event":"tick","actions":[{"action":"emit_event","args":{"event":"ping"}}]}]}`)},
		},
	}
	built, err := world.BuildEntities(level, physics.NewWorld(nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(built.Entities) != 2 {
		t.Fatalf("entities = %d, want 2", len(built.Entities))
	}
	spawn_entity, ok := built.Entities["spawn"]
	if ok == false {
		t.Fatal("spawn not bound")
	}
	if built.ECS.Has[components.SpawnPoint](spawn_entity) == false {
		t.Fatal("spawn entity missing SpawnPoint component")
	}
	pickup_entity := built.Entities["pickup_a"]
	if built.ECS.Has[components.TriggerVolume](pickup_entity) == false {
		t.Fatal("pickup entity missing TriggerVolume component")
	}
	if built.ECS.Has[components.Collider](pickup_entity) == false {
		t.Fatal("pickup entity missing physics trigger collider")
	}
	if len(built.Physics.Bodies()) == 0 {
		t.Fatal("world physics has no trigger bodies")
	}
	if built.ECS.Has[script.Component](pickup_entity) == false {
		t.Fatal("pickup entity missing script component")
	}
	_ = ecs.EntityID(0)

}

func TestSession_UsesECS(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "test",
		Name:          "Test",
		Style:         "test",
		Mode:          levels.ModeArena,
		Rules:         &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}},
			{ID: "exit", Type: "level_exit", Transform: levels.TransformSpec{Position: levels.Vec3{4, 0, 0}}, Properties: json.RawMessage(`{"target_level":"next"}`)},
		},
	}
	sim, err := session.NewFromLevel(level, physics.NewMesh(nil), session.Config{
		Players: []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}},
	})
	if err != nil {
		t.Fatal(err)
	}
	actor := sim.ActorByOwner(0)
	if actor == nil {
		t.Fatal("missing human actor")
	}
	entity_id, ok := sim.ActorEntity(actor.ID)
	if ok == false {
		t.Fatal("actor has no ECS entity")
	}
	if sim.ActorByEntity(entity_id) != actor {
		t.Fatal("actor component mismatch")
	}
	if sim.LevelWorld() == nil || sim.LevelWorld().ECS.Count() < 2 {
		t.Fatal("level world entities missing")
	}

}
