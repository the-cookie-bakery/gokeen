package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/engine/script"
import "gokeen/levels"
import "testing"

func TestSession_FriendlyFireSpawnProtectionAndObjectives(t *testing.T) {

	friendly := true
	protection := float32(0.5)
	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "mode_rules",
		Name:          "Mode Rules",
		Style:         "arena",
		Mode:          levels.ModeArena,
		Rules: &levels.Rules{
			PogoAllowed: false, Runtime: levels.RuntimeSession,
			FriendlyFire: &friendly, SpawnProtection: &protection,
		},
		Objectives: []levels.ObjectiveSpec{
			{ID: "first", Description: "First objective", Shared: true},
		},
		Entities: []levels.EntitySpec{
			{ID: "spawn_a", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: []byte(`{"slot":1}`)},
			{ID: "spawn_b", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, -6}}, Properties: []byte(`{"slot":2}`)},
		},
	}
	sim, err := NewFromLevel(level, physics.NewMesh(nil), Config{Players: []PlayerConfig{
		{Name: "A", Team: TeamKeen}, {Name: "B", Team: TeamKeen},
	}})
	if err != nil {
		t.Fatal(err)
	}
	attacker := sim.ActorByOwner(0)
	target := sim.ActorByOwner(1)
	if attacker.SpawnProtection != protection {
		t.Fatalf("spawn protection = %v, want %v", attacker.SpawnProtection, protection)
	}
	attacker.Position = maths.V3(0, 0, 0)
	target.Position = maths.V3(0, 0, -6)
	attacker.SpawnProtection = 0
	target.SpawnProtection = 0
	sim.SetCommand(0, Command{Yaw: 0, Fire: true})
	sim.Step(1.0 / 120.0)
	if target.Health >= target.MaxHealth {
		t.Fatalf("friendly fire did not damage teammate: %d/%d", target.Health, target.MaxHealth)
	}
	objectives := sim.Objectives()
	if len(objectives) != 1 || objectives[0].ID != "first" || objectives[0].Completed == true || objectives[0].Shared == false {
		t.Fatalf("objectives = %+v", objectives)
	}
	sim.DefineObjective("extra", "Extra", true)
	sim.recordScriptEmission(scriptEmission("objective_complete", "extra"))
	completed := false
	for _, objective := range sim.Objectives() {
		if objective.ID == "extra" && objective.Completed == true {
			completed = true
		}
	}
	if completed == false {
		t.Fatal("objective component was not marked completed")
	}

}

func TestSession_SharedCheckpointCoop(t *testing.T) {

	shared := true
	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "shared_cp",
		Name:          "Shared Checkpoint",
		Style:         "arena",
		Mode:          levels.ModeCoop,
		Rules: &levels.Rules{
			PogoAllowed: false, Runtime: levels.RuntimeSession, SharedCheckpoints: &shared,
		},
		Entities: []levels.EntitySpec{
			{ID: "spawn_a", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: []byte(`{"slot":1}`)},
			{ID: "spawn_b", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{4, 0, 0}}, Properties: []byte(`{"slot":2}`)},
			{ID: "cp", Type: "checkpoint", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: []byte(`{"size":[2,3,2]}`)},
		},
	}
	sim, err := NewFromLevel(level, physics.NewMesh(nil), Config{Players: []PlayerConfig{
		{Name: "A", Team: TeamKeen}, {Name: "B", Team: TeamKeen},
	}})
	if err != nil {
		t.Fatal(err)
	}
	first := sim.ActorByOwner(0)
	second := sim.ActorByOwner(1)
	first.Position = maths.V3(0, 0, 0)
	second.Position = maths.V3(4, 0, 0)
	sim.Step(1.0 / 120.0)
	if sim.CheckpointID(first.ID) != "cp" || sim.CheckpointID(second.ID) != "cp" {
		t.Fatalf("shared checkpoint not propagated: first=%q second=%q", sim.CheckpointID(first.ID), sim.CheckpointID(second.ID))
	}
	_ = script.Emitted{}

}

func scriptEmission(event, id string) script.Emitted {
	return script.Emitted{Event: event, Args: script.Args{"id": id}}
}
