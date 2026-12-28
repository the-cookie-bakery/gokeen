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
	columns := []string{"idle", "walk", "run", "jump", "land", "think", "alert", "aim", "attack", "hurt", "die", "dead", "special", "special_jump", "special_land", "dodge_forward", "dodge_backward", "dodge_left", "dodge_right"}
	rows := []string{"keen", "yorp", "garg", "vorticon_guard", "vorticon_grunt", "vorticon_woman", "vorticon_ninja", "vorticon_elder", "robot"}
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
		if pos.X != float32(4+4*ci) || pos.Z != float32(52-6*rj) {
			t.Fatalf("%s/%s at %v, want column %d row %d (z=%d)", props.Kind, props.State, pos, ci, rj, 52-6*rj)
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

func TestShowcaseGallerySignRowLabelsEveryColumn(t *testing.T) {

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
	columns := []string{"idle", "walk", "run", "jump", "land", "think", "alert", "aim", "attack", "hurt", "die", "dead", "special", "special_jump", "special_land", "dodge_forward", "dodge_backward", "dodge_left", "dodge_right"}
	seen := map[string]bool{}
	for _, entity := range lvl.Entities {

		if entity.Type != "showcase_sign" {
			continue
		}
		props, err := DecodeEntityProps[ShowcaseSignProps](entity)
		if err != nil {
			t.Fatal(err)
		}
		index := -1
		for i, column := range columns {
			if column == props.State {

				index = i
				break

			}
		}
		if index < 0 {
			t.Fatalf("unknown sign state %q", props.State)
		}
		pos := entity.Transform.Position
		if pos[0] != float32(4+4*index) || pos[2] != 55 || pos[1] != 1 {
			t.Fatalf("sign %q at %v, want column x=%d, z=55", props.State, pos, 4+4*index)
		}
		if _, err := store.Mesh(assets.MeshID("shared/mesh/prop/showcase_sign_" + props.State)); err != nil {
			t.Fatalf("sign %q missing mesh: %v", props.State, err)
		}
		seen[props.State] = true

	}
	if len(seen) != len(columns) {
		t.Fatalf("sign row has %d labels, want %d: %v", len(seen), len(columns), seen)
	}
	if lvl.Spawn.Position[2] <= 55 || 55 <= 52 {
		t.Fatal("sign row is not between the spawn and the Keen row")
	}

}
