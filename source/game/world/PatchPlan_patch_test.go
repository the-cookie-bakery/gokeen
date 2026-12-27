package world_test

import "gokeen/assets"
import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/script"
import "gokeen/game/components"
import "gokeen/game/world"
import "gokeen/levels"
import "encoding/json"
import "testing"

func patchTestStore(t *testing.T) *assets.Store {

	t.Helper()
	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	return store

}

func patchBaseLevel() *levels.Level {
	return &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "patch_test",
		Name:          "Patch Test",
		Style:         "arena",
		Mode:          levels.ModeCampaign,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}},
			{ID: "director", Type: "checkpoint", Transform: levels.TransformSpec{Position: levels.Vec3{2, 0, 0}}, Script: "phase"},
			{ID: "old_pickup", Type: "pickup", Transform: levels.TransformSpec{Position: levels.Vec3{4, 1, 0}}, Properties: json.RawMessage(`{"item":"pizza"}`)},
		},
		Scripts: []levels.ScriptSpec{
			{ID: "phase", Module: json.RawMessage(`{"id":"phase","rules":[{"event":"level_start","actions":[{"action":"emit_event","args":{"event":"phase_one"}}]}]}`)},
		},
	}
}

func TestLevelWorld_PlanAndApplyPatch(t *testing.T) {

	store := patchTestStore(t)
	current := patchBaseLevel()
	built, err := world.BuildLevel(store, current)
	if err != nil {
		t.Fatal(err)
	}
	spawn_id := built.Entities["spawn"]
	director_id := built.Entities["director"]
	_ = built.ECS.Set(spawn_id, components.Variables{Values: map[string]float32{"lives": 3}})
	_ = built.ECS.Set(spawn_id, components.Tags{Values: []string{"kept"}})

	next := *current
	next.Entities = append([]levels.EntitySpec(nil), current.Entities[:2]...)
	next.Entities[1].Transform.Position = levels.Vec3{3, 0, 0}
	next.Entities = append(next.Entities, levels.EntitySpec{
		ID: "new_pickup", Type: "pickup", Transform: levels.TransformSpec{Position: levels.Vec3{8, 1, 0}},
		Properties: json.RawMessage(`{"item":"soda"}`),
	})
	next.Scripts = []levels.ScriptSpec{
		{ID: "phase", Module: json.RawMessage(`{"id":"phase","rules":[{"event":"level_start","actions":[{"action":"emit_event","args":{"event":"phase_two"}}]}]}`)},
	}
	plan, err := world.PlanPatch(store, current, &next, nil, levels.BuiltinRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Added) != 1 || len(plan.Removed) != 1 || len(plan.Moved) != 1 {
		t.Fatalf("plan added=%v removed=%v moved=%v updated=%v", plan.Added, plan.Removed, plan.Moved, plan.Updated)
	}
	result, err := built.ApplyPatch(plan)
	if err != nil {
		t.Fatal(err)
	}
	if result.Added != 1 || result.Removed != 1 || result.Moved != 1 {
		t.Fatalf("result = %+v", result)
	}
	if built.Level != &next {
		t.Fatal("level pointer not updated")
	}
	if _, ok := built.Entities["old_pickup"]; ok == true {
		t.Fatal("removed entity still bound")
	}
	if _, ok := built.Entities["new_pickup"]; ok == false {
		t.Fatal("new entity not bound")
	}
	// Director entity preserved across transform-only move.
	if built.Entities["director"] != director_id {
		t.Fatal("moved entity was unnecessarily recreated")
	}
	transform, _ := built.ECS.Get[components.Transform](director_id)
	if transform.Value.Position != maths.V3(3, 0, 0) {
		t.Fatalf("director position = %v", transform.Value.Position)
	}
	variables, _ := built.ECS.Get[components.Variables](spawn_id)
	if variables.Get("lives") != 3 {
		t.Fatal("unchanged entity variables were not preserved")
	}
	if module, ok := built.Scripts.Module("phase"); ok == false || len(module.Rules) == 0 {
		t.Fatal("script engine not updated")
	}

}

func TestLevelWorld_InvalidPatchLeavesWorldUntouched(t *testing.T) {

	store := patchTestStore(t)
	current := patchBaseLevel()
	built, err := world.BuildLevel(store, current)
	if err != nil {
		t.Fatal(err)
	}
	before_count := built.ECS.Count()
	bad := *current
	bad.ID = ""
	if _, err := world.PlanPatch(store, current, &bad, nil, levels.BuiltinRegistry()); err == nil {
		t.Fatal("invalid level patch should fail planning")
	}
	if built.ECS.Count() != before_count || built.Level != current {
		t.Fatal("world mutated by failed patch planning")
	}
	bad_script := *current
	bad_script.Scripts = []levels.ScriptSpec{
		{ID: "bad", Module: json.RawMessage(`{"id":"bad","rules":[{"event":"tick","actions":[{"action":"unknown_action"}]}]}`)},
	}
	if _, err := world.PlanPatch(store, current, &bad_script, nil, levels.BuiltinRegistry()); err == nil {
		t.Fatal("unknown script action should fail validation")
	}
	if _, ok := built.ECS.Get[script.Component](built.Entities["director"]); ok == false {
		t.Fatal("existing script component removed by failed patch")
	}
	_ = ecs.EntityID(0)
	_ = maths.Vec3{}

}
