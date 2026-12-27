package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/levels"
import "encoding/json"
import "testing"

func TestSession_ScriptEventDispatch(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "event_script",
		Name:          "Event Script",
		Style:         "arena",
		Mode:          levels.ModeCampaign,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{2.5, 0.05, 0.5}}},
			{ID: "pickup_a", Type: "pickup", Transform: levels.TransformSpec{Position: levels.Vec3{2.5, 0.05, 0.5}}, Properties: json.RawMessage(`{"item":"pizza"}`)},
			{ID: "pickup_b", Type: "pickup", Transform: levels.TransformSpec{Position: levels.Vec3{2.5, 0.05, 0.5}}, Properties: json.RawMessage(`{"item":"soda"}`)},
			{ID: "listener", Type: "checkpoint", Transform: levels.TransformSpec{Position: levels.Vec3{20, 0, 0}}, Script: "listener"},
		},
		Scripts: []levels.ScriptSpec{
			{ID: "listener", Module: json.RawMessage(`{"id":"listener","rules":[
				{"event":"level_start","actions":[{"action":"emit_event","args":{"event":"started"}}]},
				{"event":"pickup","actions":[{"action":"emit_event","args":{"event":"picked_up"}},{"action":"variable_add","args":{"id":"listener","name":"picked","amount":1}}]},
				{"event":"tick","conditions":[{"name":"variable_at_least","args":{"id":"listener","name":"picked","value":2}}],"actions":[{"action":"emit_event","args":{"event":"all_collected"}}]}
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
	human.Position = maths.V3(2.5, 0.05, 0.5)
	sim.Step(1.0 / 120.0)
	sim.Step(1.0 / 120.0)
	events := sim.TakeScriptEvents()
	seen := map[string]bool{}
	for _, event := range events {
		seen[event.Event] = true
	}
	if seen["started"] == false {
		t.Fatal("expected level_start script event")
	}
	if seen["picked_up"] == false {
		t.Fatal("expected pickup-triggered script event")
	}
	if seen["all_collected"] == false {
		t.Fatal("expected variable-gated tick event")
	}

}
