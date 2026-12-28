package editor

import (
	"errors"

	gameharness "gokeen/game/harness"
	editoradapter "gokeen/game/harness/editoradapter"
	"gokeen/harness"
	"gokeen/levels"
)

// HarnessBase returns the current editor working copy. The adapter treats it
// as the immutable base until a harness transaction commits.
func (ed *editorState) HarnessBase() *levels.Level {
	if ed == nil {
		return nil
	}
	return ed.level
}

// CommitHarness records one undo point and installs the validated effective
// level produced by the harness. It never runs while live playtest owns the
// world; callers must stop playtest or pause harness use first.
func (ed *editorState) CommitHarness(previous, next *levels.Level) error {
	if ed == nil || next == nil {
		return errors.New("editor.CommitHarness: nil level")
	}
	ed.pushUndo()
	ed.level = next
	if ed.selected >= len(next.Entities) {
		ed.selected = len(next.Entities) - 1
	}
	if ed.selectedTile >= len(next.Tiles) {
		ed.selectedTile = len(next.Tiles) - 1
	}
	ed.dirty = true
	ed.sceneDirty = true
	return nil
}

// NewHarnessAdapter exposes the same tools and planner used by the Elder
// against this editor working copy. It is intended for the editing view, not
// while an in-process playtest session is authoritative.
func (ed *editorState) NewHarnessAdapter() (*editoradapter.Adapter, error) {
	bounds := gameharness.Box{
		Min: [3]float32{-10000, -1000, -10000},
		Max: [3]float32{10000, 10000, 10000},
	}
	policy := harness.Policy{
		Name: "editor-harness",
		AllowReadTools: []string{
			gameharness.ToolFindEntities, gameharness.ToolInspectEntity, gameharness.ToolFindPath,
		},
		AllowWriteKinds: []string{
			gameharness.OpPlaceTile, gameharness.OpCreateEntity, gameharness.OpSpawnItem,
			gameharness.OpSetStyle, gameharness.OpRemoveOwned,
		},
		MaxOperations: 64,
	}
	return editoradapter.New(editoradapter.Config{
		Document: ed, Principal: "editor", Policy: policy,
		Authority: gameharness.Authority{Region: &bounds},
		Styles:    []string{"arena", "keen1", "shared"},
	})
}
