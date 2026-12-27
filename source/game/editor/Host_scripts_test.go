package editor

import "gokeen/levels"
import "strings"
import "testing"

func TestEditorState_ApplyScriptModule(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "editor_script_test",
		Name:          "Editor Script Test",
		Style:         "arena",
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
	}
	library := levels.NewLibrary(t.TempDir(), nil)
	ed := &editorState{lib: library, level: level, selected: -1, selectedTile: -1}
	ed.openScriptFields()
	ed.fields[1].Value = "my_script"
	ed.fields[2].Value = `{"id":"my_script","rules":[{"event":"tick","actions":[{"action":"emit_event","args":{"event":"ping"}}]}]}`
	if err := ed.applyScriptModule(); err != nil {
		t.Fatal(err)
	}
	if len(level.Scripts) != 1 || level.Scripts[0].ID != "my_script" {
		t.Fatalf("scripts = %+v", level.Scripts)
	}
	// Adding a second script at the next free slot.
	ed.scriptSlot = 1
	ed.openScriptFields()
	ed.fields[1].Value = "second"
	ed.fields[2].Value = `{"id":"second","rules":[]}`
	if err := ed.applyScriptModule(); err != nil {
		t.Fatal(err)
	}
	if len(level.Scripts) != 2 {
		t.Fatalf("scripts = %+v", level.Scripts)
	}
	// Invalid JSON must fail without modifying the level.
	ed.scriptSlot = 0
	ed.openScriptFields()
	ed.fields[2].Value = `{"id":"broken"`
	if err := ed.applyScriptModule(); err == nil {
		t.Fatal("invalid script JSON should be rejected")
	}
	if level.Scripts[0].ID != "my_script" {
		t.Fatalf("level scripts mutated on invalid apply: %+v", level.Scripts)
	}

}

func TestEditorState_ScriptRenameCleanupDiagnosticsDelete(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "editor_script_refs",
		Name:          "Script Refs",
		Style:         "arena",
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Script: "old_script"},
		},
		Scripts: []levels.ScriptSpec{
			{ID: "old_script", Module: []byte(`{"id":"old_script","rules":[{"event":"tick","actions":[{"action":"emit_event","args":{"event":"ping"}}]}]}`)},
		},
	}
	library := levels.NewLibrary(t.TempDir(), nil)
	ed := &editorState{lib: library, level: level, selected: -1, selectedTile: -1}
	ed.scriptSlot = 0
	ed.openScriptFields()
	// Unknown action diagnostics include module/rule/action source.
	ed.fields[2].Value = `{"id":"old_script","rules":[{"event":"tick","actions":[{"action":"missing_action"}]}]}`
	if err := ed.applyScriptModule(); err == nil || strings.Contains(err.Error(), "old_script") == false {
		t.Fatalf("expected diagnostic naming module, got %v", err)
	}
	// Rename updates referencing entities.
	ed.openScriptFields()
	ed.fields[1].Value = "renamed_script"
	ed.fields[2].Value = `{"id":"renamed_script","rules":[{"event":"tick","actions":[{"action":"emit_event","args":{"event":"ping"}}]}]}`
	if err := ed.applyScriptModule(); err != nil {
		t.Fatal(err)
	}
	if ed.level.Entities[0].Script != "renamed_script" || ed.level.Scripts[0].ID != "renamed_script" {
		t.Fatalf("rename did not update references: entity=%q script=%q", ed.level.Entities[0].Script, ed.level.Scripts[0].ID)
	}
	// Delete while referenced fails validation.
	ed.openScriptFields()
	ed.fields[3].Value = "YES"
	if err := ed.applyScriptModule(); err == nil {
		t.Fatal("deleting a referenced script should fail validation")
	}
	// Clear reference and delete succeeds.
	ed.level.Entities[0].Script = ""
	if err := ed.applyScriptModule(); err != nil {
		t.Fatal(err)
	}
	if len(ed.level.Scripts) != 0 {
		t.Fatalf("scripts after delete = %+v", ed.level.Scripts)
	}
	if len(ed.undo) == 0 {
		t.Fatal("script edits should push undo state")
	}

}
