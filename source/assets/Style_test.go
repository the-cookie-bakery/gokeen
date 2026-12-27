package assets

import "testing"

func TestStyleChainAndResolution(t *testing.T) {

	p := NewPack()
	p.Materials["arena/material/tile/floor"] = Material{ID: "arena/material/tile/floor", BaseColor: [4]float32{1, 1, 1, 1}}
	p.Materials["arena/material/light/warm"] = Material{ID: "arena/material/light/warm", BaseColor: [4]float32{1, 1, 1, 1}}
	p.Materials["keen1/material/tile/floor"] = Material{ID: "keen1/material/tile/floor", BaseColor: [4]float32{1, 1, 1, 1}}
	p.Styles["shared"] = Style{FormatVersion: StyleFormatVersion, ID: "shared", Name: "Shared", Series: "gokeen"}
	p.Styles["arena"] = Style{
		FormatVersion: StyleFormatVersion, ID: "arena", Name: "Arena", Series: "gokeen",
		FallbackStyle: "shared",
		Tiles:         map[string]MaterialID{"floor": "arena/material/tile/floor"},
		Lights:        map[string]StyleLight{"warm": {VisibleMaterial: "arena/material/light/warm"}},
	}
	p.Styles["keen1"] = Style{
		FormatVersion: StyleFormatVersion, ID: "keen1", Name: "Keen 1", Series: "keen",
		FallbackStyle: "arena",
		Tiles:         map[string]MaterialID{"floor": "keen1/material/tile/floor"},
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("valid styles rejected: %v", err)
	}
	if mat, ok := p.TileMaterial("keen1", "floor"); ok == false || mat != "keen1/material/tile/floor" {
		t.Fatalf("keen1 floor material = %q, %v", mat, ok)
	}
	if mat, ok := p.TileMaterial("keen1", "wall"); ok == true {
		t.Fatalf("unexpected inherited wall material: %q", mat)
	}
	if mat, ok := p.LightMaterial("keen1", "warm", true); ok == false || mat != "arena/material/light/warm" {
		t.Fatalf("keen1 fallback warm light material = %q, %v", mat, ok)
	}
	if len(p.StyleChain("keen1")) != 3 {
		t.Fatalf("keen1 style chain length = %d", len(p.StyleChain("keen1")))
	}

	data, err := WritePack(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadPack(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Styles) != 3 || got.Styles["keen1"].FallbackStyle != "arena" {
		t.Fatalf("styles did not round-trip: %+v", got.Styles)
	}

}

func TestStyleValidationRejectsCyclesAndMissingMaterials(t *testing.T) {

	p := NewPack()
	p.Styles["a"] = Style{FormatVersion: StyleFormatVersion, ID: "a", Name: "A", Series: "x", FallbackStyle: "b"}
	p.Styles["b"] = Style{FormatVersion: StyleFormatVersion, ID: "b", Name: "B", Series: "x", FallbackStyle: "a"}
	if err := p.Validate(); err == nil {
		t.Fatal("fallback cycle accepted")
	}
	p = NewPack()
	p.Styles["a"] = Style{
		FormatVersion: StyleFormatVersion, ID: "a", Name: "A", Series: "x",
		Tiles: map[string]MaterialID{"floor": "a/material/tile/missing"},
	}
	if err := p.Validate(); err == nil {
		t.Fatal("missing tile material accepted")
	}

}
