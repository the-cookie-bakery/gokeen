package session

import engcamera "gokeen/engine/camera"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/game/components"
import "gokeen/levels"
import "encoding/json"
import "testing"

func TestSession_ScriptActionsAndConditions(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "script_actions",
		Name:          "Script Actions",
		Style:         "arena",
		Mode:          levels.ModeCampaign,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}},
			{ID: "director", Type: "checkpoint", Transform: levels.TransformSpec{Position: levels.Vec3{2, 0, 0}}, Script: "director"},
		},
		Scripts: []levels.ScriptSpec{
			{ID: "director", Module: json.RawMessage(`{"id":"director","rules":[
				{"event":"tick","conditions":[{"name":"time_after","args":{"seconds":0}}],"actions":[
					{"action":"entity_add_tag","args":{"id":"director","tag":"observed"}},
					{"action":"entity_set_position","args":{"id":"director","x":5,"y":1,"z":2}},
					{"action":"entity_apply_damage","args":{"id":"actor:0","amount":25}},
					{"action":"variable_add","args":{"id":"director","name":"phase","amount":1}},
					{"action":"objective_complete","args":{"id":"first_objective"}},
					{"action":"camera_cut","args":{"eye_x":1,"eye_y":2,"eye_z":3,"target_x":4,"target_y":5,"target_z":6}},
					{"action":"entity_spawn","args":{"prefab":"pickup","id":"script_spawn","x":8,"y":1,"z":2,"properties":"{\"item\":\"soda\"}"}}
				]},
				{"event":"tick","conditions":[{"name":"entity_has_tag","args":{"id":"director","tag":"observed"}}],"actions":[
					{"action":"entity_remove_tag","args":{"id":"director","tag":"observed"}}
				]}
			]}`)},
		},
	}
	sim, err := NewFromLevel(level, physics.NewMesh(nil), Config{
		Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}},
	})
	if err != nil {
		t.Fatal(err)
	}
	human := sim.ActorByOwner(0)
	human.SpawnProtection = 0
	step_events := sim.Step(1.0 / 120.0)
	events := sim.TakeScriptEvents()
	if len(events) < 1 || events[0].Event != "objective_complete" {
		t.Fatalf("script events = %+v", events)
	}
	if sim.ObjectiveCompleted("first_objective") == false {
		t.Fatal("objective should be marked completed")
	}
	snapshot := sim.Snapshot()
	if len(snapshot.Objectives) != 1 || snapshot.Objectives[0] != "first_objective" {
		t.Fatalf("snapshot objectives = %v", snapshot.Objectives)
	}
	if len(snapshot.Variables) != 1 || snapshot.Variables[0].Entity != "director" || snapshot.Variables[0].Name != "phase" || snapshot.Variables[0].Value != 1 {
		t.Fatalf("snapshot variables = %+v", snapshot.Variables)
	}
	if len(snapshot.Tags) != 1 || snapshot.Tags[0].Entity != "director" || snapshot.Tags[0].Tag != "observed" {
		t.Fatalf("snapshot tags = %+v", snapshot.Tags)
	}
	saw_objective_event := false
	for _, event := range step_events {
		if event.Type == EventObjectiveComplete {
			saw_objective_event = true
		}
	}
	if saw_objective_event == false {
		t.Fatal("expected session objective_complete event")
	}
	requests := sim.TakeCameraRequests()
	if len(requests) != 1 || requests[0].State.Eye != maths.V3(1, 2, 3) || requests[0].State.Target != maths.V3(4, 5, 6) {
		t.Fatalf("camera requests = %+v", requests)
	}
	if requests[0].State.Projection.Kind != engcamera.ProjectionPerspective {
		t.Fatalf("camera projection = %+v", requests[0].State.Projection)
	}
	director_id := sim.LevelWorld().Entities["director"]
	transform, found := sim.ECS().Get[components.Transform](director_id)
	if found == false || transform.Value.Position != maths.V3(5, 1, 2) {
		t.Fatalf("director transform = %+v found=%v", transform, found)
	}
	tags, found := sim.ECS().Get[components.Tags](director_id)
	if found == false || tags.Has("observed") == false {
		t.Fatalf("director tags = %+v found=%v", tags, found)
	}
	actor_entity, has_actor := sim.LevelWorld().Builder.ResolveID("actor:0")
	mapped_entity, mapped_ok := sim.ActorEntity(human.ID)
	t.Logf("actor entity=%v ok=%v map=%v/%v", actor_entity, has_actor, mapped_entity, mapped_ok)
	if actor_entity != 0 && human.SpawnProtection == 0 {

		hc, hok := sim.ECS().Get[components.Health](actor_entity)
		t.Logf("health initial? %+v %v", hc, hok)

	}
	if actor_entity != 0 {
		if hc, ok := sim.ECS().Get[components.Health](actor_entity); ok == true {
			t.Logf("component health=%+v", *hc)
		} else {
			t.Logf("no health component")
		}
	}
	if human.Health != human.MaxHealth-25 {
		t.Fatalf("human health = %d/%d", human.Health, human.MaxHealth)
	}
	spawned_id, spawned_ok := sim.LevelWorld().Builder.ResolveID("script_spawn")
	if spawned_ok == false {
		t.Fatal("script-spawned entity was not bound")
	}
	spawned_transform, has_transform := sim.ECS().Get[components.Transform](spawned_id)
	if has_transform == false || spawned_transform.Value.Position != maths.V3(8, 1, 2) {
		t.Fatalf("spawned transform = %+v found=%v", spawned_transform, has_transform)
	}
	spawned_pickup, has_pickup := sim.ECS().Get[components.Pickup](spawned_id)
	if has_pickup == false || spawned_pickup.Item != "soda" {
		t.Fatalf("spawned pickup = %+v found=%v", spawned_pickup, has_pickup)
	}
	// Second tick executes the tag condition and removes the tag.
	sim.Step(1.0 / 120.0)
	tags, _ = sim.ECS().Get[components.Tags](director_id)
	if tags != nil && tags.Has("observed") == true {
		t.Fatal("expected condition action to remove tag")
	}

}
