package editor

import "gokeen/assets"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/levels"
import "os"
import "testing"

type fakePlaytest struct {
	steps   int
	applied []*levels.Level
	closed  bool
	event   PlaytestEvent
}

func (f *fakePlaytest) Step(dt float32) error {

	f.steps++
	return nil

}

func (f *fakePlaytest) Render(alpha float32, frame_dt float32) error { return nil }

func (f *fakePlaytest) Poll() (PlaytestEvent, error) { return f.event, nil }

func (f *fakePlaytest) ApplyLevel(level *levels.Level) error {

	f.applied = append(f.applied, level)
	return nil

}

func (f *fakePlaytest) SetEditing(editing bool) {}

func (f *fakePlaytest) Close() error {

	f.closed = true
	return nil

}

type fakeHost struct {
	lib      *levels.Library
	playtest *fakePlaytest
	frames   int
}

func (h *fakeHost) Library() *levels.Library      { return h.lib }
func (h *fakeHost) Store() *assets.Store          { return nil }
func (h *fakeHost) Renderer() *vulkan.Renderer    { return nil }
func (h *fakeHost) Window() *sdl2.Window          { return nil }
func (h *fakeHost) Signals() <-chan os.Signal     { return nil }
func (h *fakeHost) MouseSensitivity() float32     { return 1 }
func (h *fakeHost) PollUIInput() (UIInput, error) { return UIInput{}, nil }
func (h *fakeHost) StartPlaytest(level *levels.Level) (PlaytestSession, error) {
	return h.playtest, nil
}
func (h *fakeHost) AdvanceFrame() bool {

	h.frames++
	return false

}

func TestEditorSession_LivePlaytestLifecycleAndPatch(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "live_test",
		Name:          "Live Test",
		Style:         "arena",
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
	}
	library := levels.NewLibrary(t.TempDir(), nil)
	playtest := &fakePlaytest{}
	host := &fakeHost{lib: library, playtest: playtest}
	ed := &editorState{lib: library, level: level, selected: -1, selectedTile: -1}
	session := &editorSession{host: host, ed: ed, keys: make(map[int]bool), mouse: make(map[int]bool)}
	session.startOrTogglePlaytest()
	if session.playtest == nil || session.playView == false {
		t.Fatal("live playtest did not start in play view")
	}
	if err := session.Step(1.0 / 120.0); err != nil {
		t.Fatal(err)
	}
	if playtest.steps != 1 {
		t.Fatalf("playtest steps = %d", playtest.steps)
	}
	// Edit while playtest keeps running: sceneDirty applies the current level live.
	updated := *level
	updated.Name = "Live Edited"
	ed.level = &updated
	ed.sceneDirty = true
	if err := session.Step(1.0 / 120.0); err != nil {
		t.Fatal(err)
	}
	if len(playtest.applied) != 1 || playtest.applied[0].Name != "Live Edited" {
		t.Fatalf("live patch not applied: %+v", playtest.applied)
	}
	// Toggle back to editor view while the playtest stays alive.
	playtest.event = PlaytestEvent{ToggleEdit: true}
	driver := &editorDriver{session: session}
	if _, err := driver.Poll(); err != nil {
		t.Fatal(err)
	}
	if session.playView == true || session.playtest == nil {
		t.Fatal("expected editor view with playtest still attached")
	}
	session.startOrTogglePlaytest()
	if session.playView == false {
		t.Fatal("expected resume playtest view")
	}
	session.stopPlaytest()
	if session.playtest != nil || playtest.closed == false {
		t.Fatal("expected playtest to close")
	}

}

func TestEditorModuleAwarenessPaletteAndObjectives(t *testing.T) {

	pack := PaletteTestPack()
	arena_palette := editorPaletteForMode(pack, "test", levels.ModeArena)
	coop_palette := editorPaletteForMode(pack, "test", levels.ModeCoop)
	if len(arena_palette) >= len(coop_palette) {
		t.Fatalf("arena palette should exclude mode-restricted entries: arena=%d coop=%d", len(arena_palette), len(coop_palette))
	}
	found_checkpoint := false
	for _, entry := range arena_palette {
		if entry.Type == "checkpoint" {
			found_checkpoint = true
		}
	}
	if found_checkpoint == true {
		t.Fatal("arena palette should not offer checkpoints")
	}
	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "editor_objectives",
		Name:          "Editor Objectives",
		Style:         "arena",
		Mode:          levels.ModeCoop,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
	}
	library := levels.NewLibrary(t.TempDir(), nil)
	ed := &editorState{lib: library, level: level, selected: -1, selectedTile: -1}
	ed.openObjectiveFields()
	ed.fields[1].Value = "shared_goal"
	ed.fields[2].Value = "Solve together"
	ed.fields[3].Value = "YES"
	if err := ed.applyObjective(); err != nil {
		t.Fatal(err)
	}
	if len(level.Objectives) != 1 || level.Objectives[0].ID != "shared_goal" || level.Objectives[0].Shared == false {
		t.Fatalf("objectives = %+v", level.Objectives)
	}

}

func TestEditorCampaignSpawnSlotValidation(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "campaign_slot_test",
		Name:          "Campaign Slot",
		Style:         "arena",
		Mode:          levels.ModeCampaign,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: []byte(`{"slot":1}`)},
		},
	}
	library := levels.NewLibrary(t.TempDir(), nil)
	ed := &editorState{lib: library, level: level, selected: 0, selectedTile: -1}
	if _, err := entityPropFields(level.Entities[0]); err != nil {
		t.Fatal(err)
	}
	fields, _ := entityPropFields(level.Entities[0])
	ed.fields = fields
	for i := range ed.fields {
		if ed.fields[i].Key == "slot" {
			ed.fields[i].Value = "2"
		}
	}
	if err := ed.applyProperties(); err == nil {
		t.Fatal("campaign mode should reject player slot 2")
	}

}
