package assets

import "testing"

func TestEmbeddedPackLoads(t *testing.T) {

	p, err := LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Meshes) == 0 || len(p.Materials) == 0 || len(p.Textures) == 0 {
		t.Fatalf("empty embedded pack: meshes=%d materials=%d textures=%d", len(p.Meshes), len(p.Materials), len(p.Textures))
	}
	if _, ok := p.Meshes["shared/mesh/character/keen_skinned"]; ok == false {
		t.Fatal("embedded pack is missing shared character mesh")
	}
	if _, ok := p.Styles["arena"]; ok == false {
		t.Fatal("embedded pack is missing arena style")
	}
	st, ok := p.Styles["keen1"]
	if ok == false {
		t.Fatal("embedded pack is missing keen1 style")
	}
	if st.Name != "Keen 1: Marooned on Mars" || st.Episode != 1 || st.FallbackStyle != "shared" {
		t.Fatalf("keen1 style: %+v", st)
	}

}
