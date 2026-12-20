package assets

import "testing"

func TestSourceManifestRoundTrip(t *testing.T) {
	m := &SourceManifest{
		FormatVersion: SourceManifestVersion,
		Style:         "legacy64",
		Assets: []SourceAsset{{
			ID:       "legacy64/mesh/level/level1_visual",
			Kind:     "mesh",
			Style:    "legacy64",
			Category: "level",
			Group:    "level1",
			Path:     "levels/level1/visual.gltf",
			MeshID:   "legacy64/mesh/level/level1_visual",
		}},
	}
	data, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	got, err := LoadSourceManifest(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Assets) != 1 || got.Assets[0].MeshID != "legacy64/mesh/level/level1_visual" {
		t.Fatalf("manifest: %+v", got)
	}
}

func TestSourceManifestRejectsDuplicates(t *testing.T) {
	m := &SourceManifest{
		FormatVersion: SourceManifestVersion,
		Style:         "shared",
		Assets: []SourceAsset{
			{ID: "shared/audio/audio/ui_a", Kind: "audio", Style: "shared", Category: "audio", Group: "ui", Path: "audio/ui/a.wav"},
			{ID: "shared/audio/audio/ui_a", Kind: "audio", Style: "shared", Category: "audio", Group: "ui", Path: "audio/ui/b.wav"},
		},
	}
	if err := m.Validate(); err == nil {
		t.Fatal("expected duplicate error")
	}
}

func TestSourceManifestRejectsOldFlatIDs(t *testing.T) {
	m := &SourceManifest{
		FormatVersion: SourceManifestVersion,
		Style:         "shared",
		Assets: []SourceAsset{{
			ID: "sfx_ui_click", Kind: "audio", Style: "shared", Category: "audio", Group: "ui", Path: "audio/ui/click.wav",
		}},
	}
	if err := m.Validate(); err == nil {
		t.Fatal("expected invalid asset id error")
	}
}
