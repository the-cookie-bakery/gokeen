package main

import "crypto/sha256"
import "encoding/hex"
import "encoding/json"
import "gokeen/assets"
import "os"
import "path/filepath"
import "strings"
import "testing"

func TestAssetconv_GoldenPackHash(t *testing.T) {

	pack_dir := filepath.Join("..", "..", "source", "assets", "pack")
	data, err := os.ReadFile(filepath.Join(pack_dir, "gokeen.gkp"))
	if err != nil {

		t.Fatal(err)
	}

	raw_hash, err := os.ReadFile(filepath.Join(pack_dir, "gokeen.sha256"))
	if err != nil {

		t.Fatal(err)
	}

	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	want := strings.TrimSpace(string(raw_hash))
	if got != want {

		t.Fatalf("pack hash %s does not match golden %s", got, want)
	}

}

func TestAssetconv_SourceManifestRoundTripAndDeterminism(t *testing.T) {

	pack := assets.NewPack()
	pack.Styles["arena"] = assets.Style{ID: "arena", Name: "Arena"}
	pack.Styles["shared"] = assets.Style{ID: "shared", Name: "Shared"}
	manifests := map[string][]assets.SourceAsset{
		"shared": {
			{ID: "shared/mesh/item/key", Kind: "mesh", Style: "shared", Category: "item", Group: "key", Path: "common/items/key/key.blend", MeshID: "shared/mesh/item/key"},
			{ID: "shared/mesh/item/gun", Kind: "mesh", Style: "shared", Category: "item", Group: "gun", Path: "common/items/gun/gun.blend", MeshID: "shared/mesh/item/gun"},
		},
		"arena": {
			{ID: "arena/mesh/block/floor", Kind: "mesh", Style: "arena", Category: "block", Group: "floor", Path: "arena/blocks/floor/floor.blend", MeshID: "arena/mesh/block/floor"},
		},
	}
	root := t.TempDir()
	if err := writeRawManifests(root, pack, manifests); err != nil {

		t.Fatal(err)
	}

	first, err := os.ReadFile(filepath.Join(root, "common", "manifest.json"))
	if err != nil {

		t.Fatal(err)
	}

	parsed, err := assets.LoadSourceManifest(first)
	if err != nil {

		t.Fatal(err)
	}

	if len(parsed.Assets) != 2 || parsed.Assets[0].ID != "shared/mesh/item/gun" || parsed.Assets[1].ID != "shared/mesh/item/key" {

		t.Fatalf("manifest entries are not sorted deterministically: %+v", parsed.Assets)
	}

	second_root := t.TempDir()
	if err := writeRawManifests(second_root, pack, manifests); err != nil {

		t.Fatal(err)
	}

	second, err := os.ReadFile(filepath.Join(second_root, "common", "manifest.json"))
	if err != nil {

		t.Fatal(err)
	}

	if string(first) != string(second) {

		t.Fatal("source manifest output is not deterministic")
	}

}

func TestAssetconv_ReportDeterminism(t *testing.T) {

	report := assetReport{Assets: []reportAsset{
		{ID: "shared/mesh/item/gun", Source: "common/items/gun/gun.blend", Meshes: 1, Vertices: 10, Triangles: 4, Materials: 1, Textures: 1},
		{ID: "arena/mesh/block/floor", Source: "arena/blocks/floor/floor.blend", Meshes: 1, Vertices: 24, Triangles: 12, Materials: 1, Textures: 1},
	}}
	root := t.TempDir()
	first_path := filepath.Join(root, "first.json")
	second_path := filepath.Join(root, "second.json")
	if err := writeReport(first_path, report); err != nil {

		t.Fatal(err)
	}

	if err := writeReport(second_path, report); err != nil {

		t.Fatal(err)
	}

	first, err := os.ReadFile(first_path)
	if err != nil {

		t.Fatal(err)
	}

	second, err := os.ReadFile(second_path)
	if err != nil {

		t.Fatal(err)
	}

	if string(first) != string(second) {

		t.Fatal("asset report output is not deterministic")
	}

	var decoded assetReport
	if err := json.Unmarshal(first, &decoded); err != nil {

		t.Fatal(err)
	}

	if len(decoded.Assets) != 2 {

		t.Fatalf("decoded report entries = %d", len(decoded.Assets))
	}

}
