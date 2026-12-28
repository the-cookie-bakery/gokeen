package levels

import "gokeen/assets"
import "testing"

func TestEmbeddedLevelsLoad(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []LevelID{"arena"} {

		lvl, err := LoadEmbedded(id, StoreResolver{Store: store}, BuiltinRegistry())
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if lvl.ID != id {
			t.Fatalf("%s: %+v", id, lvl)
		}
		if id == "arena" && len(lvl.Geometry) < 2 {
			t.Fatalf("%s: expected split arena geometry: %+v", id, lvl)
		}
		if lvl.Rules == nil {
			t.Fatalf("%s: missing explicit rules", id)
		}
		wantPogo := id != "arena"
		if lvl.PogoAllowed() != wantPogo {
			t.Fatalf("%s: pogo_allowed=%v, want %v", id, lvl.PogoAllowed(), wantPogo)
		}

	}

}

func TestShowcaseLevelIsPassiveGallery(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	lvl, err := LoadEmbedded("showcase_test", StoreResolver{Store: store}, BuiltinRegistry())
	if err != nil {
		t.Fatalf("showcase_test: %v", err)
	}
	if len(lvl.Scripts) != 0 || len(lvl.Triggers) != 0 || len(lvl.Objectives) != 0 {
		t.Fatalf("showcase_test must not define scripts, triggers, or objectives: scripts=%d triggers=%d objectives=%d",
			len(lvl.Scripts), len(lvl.Triggers), len(lvl.Objectives))
	}
	showcases := 0
	for _, entity := range lvl.Entities {
		if entity.Type == "showcase" {
			showcases++
		}
	}
	if showcases == 0 {
		t.Fatal("showcase_test has no showcase entities")
	}

}

func TestShowcaseGalleryIsAnimationStateGrid(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	lvl, err := LoadEmbedded("showcase_test", StoreResolver{Store: store}, BuiltinRegistry())
	if err != nil {
		t.Fatal(err)
	}
	columns := []string{"idle", "walk", "run", "jump", "land", "think", "alert", "aim", "attack", "hurt", "conk", "die", "dead", "special", "special_jump", "special_land", "dodge_forward", "dodge_backward", "dodge_left", "dodge_right"}
	rows := []string{"keen", "yorp", "garg", "vorticon_guard", "vorticon_grunt", "vorticon_ninja", "vorticon_woman", "robot"}
	colIndex, rowIndex := map[string]int{}, map[string]int{}
	for i, c := range columns {
		colIndex[c] = i
	}
	for i, r := range rows {
		rowIndex[r] = i
	}
	seen := map[string]map[string]bool{}
	for _, entity := range lvl.Entities {

		if entity.Type != "showcase" {
			continue
		}
		props, err := DecodeEntityProps[ShowcaseProps](entity)
		if err != nil {
			t.Fatal(err)
		}
		ci, ok := colIndex[props.State]
		rj, rk := rowIndex[props.Kind]
		if ok == false || rk == false {
			t.Fatalf("unknown showcase %s/%s", props.Kind, props.State)
		}
		pos := entity.Transform.Position.Vector()
		if pos.X != float32(4+4*ci) || pos.Z != float32(4+8*rj) {
			t.Fatalf("%s/%s at %v, want column %d row %d", props.Kind, props.State, pos, ci, rj)
		}
		if seen[props.Kind] == nil {
			seen[props.Kind] = map[string]bool{}
		}
		if seen[props.Kind][props.State] == true {
			t.Fatalf("duplicate %s/%s", props.Kind, props.State)
		}
		seen[props.Kind][props.State] = true

	}
	for _, r := range rows {
		for _, state := range ShowcaseStates(r) {
			if seen[r][state] == false {
				t.Fatalf("missing %s/%s", r, state)
			}
		}
	}

}
