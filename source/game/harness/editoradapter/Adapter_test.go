package editoradapter

import gameharness "gokeen/game/harness"
import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "testing"

type fakeDocument struct {
	current *levels.Level
	undo    []*levels.Level
	commits int
}

func (d *fakeDocument) HarnessBase() *levels.Level { return d.current }

func (d *fakeDocument) CommitHarness(previous, next *levels.Level) error {

	data, _ := json.Marshal(previous)
	var saved levels.Level
	_ = json.Unmarshal(data, &saved)
	data, _ = json.Marshal(next)
	var installed levels.Level
	_ = json.Unmarshal(data, &installed)
	d.undo = append(d.undo, &saved)
	d.current = &installed
	d.commits++
	return nil

}

func (d *fakeDocument) undoAction() {

	if len(d.undo) == 0 {
		return
	}
	d.current = d.undo[len(d.undo)-1]
	d.undo = d.undo[:len(d.undo)-1]

}

func editorLevel() *levels.Level {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "editor_harness", Name: "Editor Harness",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 1, 0}},
	}
	for x := 0; x <= 2; x++ {
		level.Tiles = append(level.Tiles, levels.TileSpec{ID: "floor_" + string(rune('a'+x)), Kind: "floor", Position: levels.Vec3{float32(x), 0, 0}})
	}
	return level

}

func invoke(t *testing.T, adapter *Adapter, tool string, args any) harness.Result {

	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return adapter.Service().Invoke(harness.Principal{ID: "editor", Active: true}, harness.Call{Tool: tool, Args: data})

}

func TestAdapter_EditorCommitsUndoAndRefresh(t *testing.T) {

	doc := &fakeDocument{current: editorLevel()}
	adapter, err := New(Config{
		Document: doc, Styles: []string{"arena", "keen1"},
		Policy: harness.Policy{
			AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolFindPath},
			AllowWriteKinds: []string{gameharness.OpPlaceTile, gameharness.OpSpawnItem, gameharness.OpCreateEntity, gameharness.OpSetStyle, gameharness.OpRemoveOwned},
			MaxOperations:   16,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	result := invoke(t, adapter, gameharness.ToolPlaceTiles, map[string]any{
		"expected_revision": 0,
		"operations":        []map[string]any{{"id": "t1", "kind": gameharness.OpPlaceTile, "payload": map[string]any{"kind": "floor", "position": []float32{3, 0, 0}}}},
	})
	if result.OK == false {
		t.Fatalf("place = %+v", result)
	}
	if len(doc.current.Tiles) != 4 || doc.commits != 1 || len(doc.undo) != 1 || len(adapter.World().Base().Tiles) != 3 {
		t.Fatalf("tiles=%d commits=%d undo=%d base=%d", len(doc.current.Tiles), doc.commits, len(doc.undo), len(adapter.World().Base().Tiles))
	}
	// The working copy is the effective level; the frozen authored base used by
	// the harness still has three tiles and cannot be removed.
	protected := invoke(t, adapter, gameharness.ToolRemoveOwned, map[string]any{
		"expected_revision": 1,
		"operations":        []map[string]any{{"id": "r1", "kind": gameharness.OpRemoveOwned, "target": "base/tile/floor_a"}},
	})
	if protected.OK == true || protected.Rejection.Code != "not_owned" {
		t.Fatalf("remove base = %+v", protected)
	}
	// A human undo is adopted by Refresh; overlay objects disappear and the
	// revision advances without calling the document commit hook.
	doc.undoAction()
	if err := adapter.Refresh(); err != nil {
		t.Fatal(err)
	}
	if len(doc.current.Tiles) != 3 || len(adapter.World().Owned()) != 0 || adapter.World().Revision() != 2 || doc.commits != 1 {
		t.Fatalf("refresh failed: tiles=%d owned=%d rev=%d commits=%d", len(doc.current.Tiles), len(adapter.World().Owned()), adapter.World().Revision(), doc.commits)
	}

}
