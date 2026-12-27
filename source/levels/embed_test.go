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
