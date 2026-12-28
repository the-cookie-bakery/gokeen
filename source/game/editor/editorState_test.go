package editor

import gameharness "gokeen/game/harness"
import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "testing"

func TestEditorState_HarnessAdapterCommitsWithUndo(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "editor_harness", Name: "Editor Harness",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 1, 0}},
	}
	for x := 0; x <= 2; x++ {
		level.Tiles = append(level.Tiles, levels.TileSpec{ID: "tile_" + string(rune('a'+x)), Kind: "floor", Position: levels.Vec3{float32(x), 0, 0}})
	}
	state := &editorState{level: level, selected: -1, selectedTile: -1}
	adapter, err := state.NewHarnessAdapter()
	if err != nil {
		t.Fatal(err)
	}
	args, _ := json.Marshal(map[string]any{
		"expected_revision": 0,
		"operations": []map[string]any{{
			"id": "t1", "kind": gameharness.OpPlaceTile,
			"payload": map[string]any{"kind": "floor", "position": []float32{3, 0, 0}},
		}},
	})
	result := adapter.Service().Invoke(harness.Principal{ID: "editor", Active: true}, harness.Call{Tool: gameharness.ToolPlaceTiles, Args: args})
	if result.OK == false {
		t.Fatalf("place = %+v", result)
	}
	if len(state.level.Tiles) != 4 || len(state.undo) != 1 || state.dirty == false || state.sceneDirty == false {
		t.Fatalf("tiles=%d undo=%d dirty=%v sceneDirty=%v", len(state.level.Tiles), len(state.undo), state.dirty, state.sceneDirty)
	}

}
