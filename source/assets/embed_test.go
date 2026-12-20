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
	if _, ok := p.Meshes["shared/mesh/character/keen"]; !ok {
		t.Fatal("embedded pack is missing shared character mesh")
	}
	if _, ok := p.Styles["arena"]; !ok {
		t.Fatal("embedded pack is missing arena style")
	}
	if _, ok := p.Styles["keen1"]; ok {
		t.Fatal("embedded pack still contains deleted keen1 style")
	}
}
