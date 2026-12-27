package session

import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/game/components"
import "gokeen/levels"
import "encoding/json"
import "testing"

func TestSession_ScriptTimerAndGenericEvent(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "timer_script",
		Name:          "Timer Script",
		Style:         "arena",
		Mode:          levels.ModeCampaign,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}},
			{ID: "director", Type: "checkpoint", Transform: levels.TransformSpec{Position: levels.Vec3{4, 0, 0}}, Script: "timer_script"},
		},
		Scripts: []levels.ScriptSpec{
			{ID: "timer_script", Module: json.RawMessage(`{"id":"timer_script","rules":[
				{"event":"level_start","actions":[{"action":"schedule_event","args":{"id":"phase2","event":"boss_phase","delay":0.05}}]},
				{"event":"boss_phase","actions":[{"action":"emit_event","args":{"event":"boss_phase_started"}}]}
			]}`)},
		},
	}
	sim, err := NewFromLevel(level, physics.NewMesh(nil), Config{Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	sim.Step(1.0 / 120.0)
	snapshot := sim.Snapshot()
	if len(snapshot.Timers) != 1 || snapshot.Timers[0].Event != "boss_phase" {
		t.Fatalf("timers after schedule = %+v", snapshot.Timers)
	}
	saw_generic := false
	saw_script := false
	for i := 0; i < 10; i++ {

		for _, event := range sim.Step(1.0 / 120.0) {
			if event.Type == EventScript && event.Name == "boss_phase_started" {
				saw_script = true
			}
		}
		for _, emitted := range sim.TakeScriptEvents() {
			if emitted.Event == "boss_phase_started" {
				saw_generic = true
			}
		}

	}
	if saw_generic == false || saw_script == false {
		t.Fatalf("timer event missing: generic=%v session=%v", saw_generic, saw_script)
	}
	if len(sim.Snapshot().Timers) != 0 {
		t.Fatal("one-shot timer should be removed after firing")
	}

}

func TestSession_ApplyScriptStateSpawnedIdempotent(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "spawn_state",
		Name:          "Spawn State",
		Style:         "arena",
		Mode:          levels.ModeCampaign,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}},
			{ID: "director", Type: "checkpoint", Transform: levels.TransformSpec{Position: levels.Vec3{4, 0, 0}}, Script: "spawner"},
		},
		Scripts: []levels.ScriptSpec{
			{ID: "spawner", Module: json.RawMessage(`{"id":"spawner","rules":[
				{"event":"level_start","actions":[
					{"action":"entity_spawn","args":{"prefab":"pickup","id":"spawned_x","x":3,"y":1,"z":2,"properties":"{\"item\":\"soda\"}"}},
					{"action":"schedule_event","args":{"id":"timer_a","event":"tick_delayed","delay":5}}
				]}
			]}`)},
		},
	}
	host, err := NewFromLevel(level, physics.NewMesh(nil), Config{Players: []PlayerConfig{{Name: "Host", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	host.Step(1.0 / 120.0)
	snapshot := host.Snapshot()
	if len(snapshot.Spawned) != 1 || snapshot.Spawned[0].SourceID != "spawned_x" {
		t.Fatalf("host spawned = %+v", snapshot.Spawned)
	}
	if len(snapshot.Timers) != 1 {
		t.Fatalf("host timers = %+v", snapshot.Timers)
	}
	client, err := NewFromLevel(level, physics.NewMesh(nil), Config{})
	if err != nil {
		t.Fatal(err)
	}
	client.ApplyScriptState(snapshot)
	client.ApplyScriptState(snapshot)
	count := 0
	client.ECS().Store[components.Spawned]().Each(func(entity_id ecs.EntityID, spawned *components.Spawned) {

		_ = entity_id
		if spawned.Prefab == "pickup" {
			count++
		}

	})
	if count != 1 {
		t.Fatalf("replicated spawned entities = %d, want 1", count)
	}
	if entity_id, ok := client.LevelWorld().Builder.ResolveID("spawned_x"); ok == false || entity_id == 0 {
		t.Fatal("replicated spawned entity not bound")
	}
	if len(client.Snapshot().Timers) != 1 {
		t.Fatalf("client timers = %+v", client.Snapshot().Timers)
	}
	empty := snapshot
	empty.Spawned = nil
	empty.Timers = nil
	client.ApplyScriptState(empty)
	remaining := 0
	client.ECS().Store[components.Spawned]().Each(func(entity_id ecs.EntityID, spawned *components.Spawned) {

		_ = entity_id
		remaining++

	})
	if remaining != 0 {
		t.Fatalf("stale spawned entities not removed: %d", remaining)
	}

}
