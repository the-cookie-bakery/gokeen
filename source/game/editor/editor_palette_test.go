package editor

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/levels"
import "math"
import "sort"
import "strings"
import "testing"

func PaletteTestPack() *assets.Pack {

	p := assets.NewPack()
	tiles := map[string]assets.MaterialID{}
	for _, kind := range levels.TileKinds() {

		if kind == levels.TileLight {
			continue
		}
		mat := assets.MaterialID("test/material/tile/" + kind)
		p.Materials[mat] = assets.Material{ID: mat, Name: kind, BaseColor: [4]float32{1, 1, 1, 1}, Shininess: 16}
		tiles[kind] = mat

	}
	lights := map[string]assets.StyleLight{}
	for _, lt := range []string{levels.LightWarm, levels.LightCool, levels.LightAlien} {

		mat := assets.MaterialID("test/material/light/" + lt)
		p.Materials[mat] = assets.Material{ID: mat, Name: lt, BaseColor: [4]float32{1, 1, 1, 1}, Shininess: 16}
		lights[lt] = assets.StyleLight{VisibleMaterial: mat}

	}
	p.Styles["test"] = assets.Style{
		FormatVersion: assets.StyleFormatVersion,
		ID:            "test", Name: "Test", Series: "test",
		Tiles: tiles, Lights: lights,
	}
	p.Styles["minimal"] = assets.Style{
		FormatVersion: assets.StyleFormatVersion,
		ID:            "minimal", Name: "Minimal", Series: "test",
		FallbackStyle: "shared",
	}
	p.Styles["shared"] = assets.Style{
		FormatVersion: assets.StyleFormatVersion,
		ID:            "shared", Name: "Shared", Series: "test",
	}
	return p

}

func TestEditorPaletteSortedBySizeShapeColor(t *testing.T) {

	palette := editorPalette(PaletteTestPack(), "test")
	if len(palette) != 35 {
		t.Fatalf("palette entries = %d, want 35 (17 entities + 12 building tiles + 6 light variants)", len(palette))
	}
	keys := make(map[string]bool)
	types := make(map[string]bool)
	lightCount := 0
	for _, entry := range palette {

		if keys[entry.Key] == true {
			t.Fatalf("duplicate palette key %q", entry.Key)
		}
		keys[entry.Key] = true
		types[entry.Type] = true
		if entry.Type == levels.TileLight {

			lightCount++
			if levels.ValidLightType(entry.LightType) == false {
				t.Fatalf("light entry %q has invalid light type %q", entry.Key, entry.LightType)
			}

		}
		if entry.Info.Display == "" || entry.Info.Shape == "" || entry.Info.SizeLabel == "" {
			t.Fatalf("incomplete metadata for %q: %+v", entry.Type, entry.Info)
		}
		if entry.Info.Color.A <= 0 {
			t.Fatalf("missing color for %q", entry.Type)
		}

	}
	if lightCount != 6 {
		t.Fatalf("palette light variants = %d, want 6", lightCount)
	}
	for _, role := range []string{"guard", "grunt", "ninja", "woman"} {
		if types["vorticon_"+role+"_spawn"] == false {
			t.Fatalf("missing Vorticon %s spawn", role)
		}
	}
	for _, kind := range levels.TileKinds() {
		if types[kind] == false {
			t.Fatalf("palette is missing tile kind %q", kind)
		}
	}
	for _, key := range []string{
		"light_warm_hidden", "light_warm_visible", "light_cool_hidden",
		"light_cool_visible", "light_alien_hidden", "light_alien_visible",
	} {
		if keys[key] == false {
			t.Fatalf("palette is missing light variant %q", key)
		}
	}
	if sort.SliceIsSorted(palette, func(i, j int) bool {

		a, b := palette[i].Info, palette[j].Info
		if a.SortVolume != b.SortVolume {
			return a.SortVolume < b.SortVolume
		}
		if a.Shape != b.Shape {
			return a.Shape < b.Shape
		}
		if a.Color.R != b.Color.R {
			return a.Color.R < b.Color.R
		}
		if a.Color.G != b.Color.G {
			return a.Color.G < b.Color.G
		}
		if a.Color.B != b.Color.B {
			return a.Color.B < b.Color.B
		}
		return a.Display < b.Display

	}) == false {
		t.Fatalf("palette is not sorted by size/shape/color: %+v", palette)
	}

}

func TestCyclePaletteWrapsAndUpdatesStatus(t *testing.T) {

	palette := editorPalette(PaletteTestPack(), "test")
	ed := &editorState{palette: 0}
	ed.cyclePalette(-1, palette)
	if ed.palette != len(palette)-1 {
		t.Fatalf("negative cycle palette=%d, want %d", ed.palette, len(palette)-1)
	}
	if strings.Contains(ed.status, palette[ed.palette].Info.Display) == false {
		t.Fatalf("status %q does not mention selected palette entry", ed.status)
	}
	ed.cyclePalette(1, palette)
	if ed.palette != 0 {
		t.Fatalf("wrap palette=%d, want 0", ed.palette)
	}

}

func TestSnapVecAndPreviewSizes(t *testing.T) {
	// snapVec returns the minimum corner of the containing grid cell.
	got := snapVec(maths.V3(1.4, 2.6, -0.6), 1.0)
	want := maths.V3(1, 2, -1)
	if got != want {
		t.Fatalf("snapVec(1.0) = %v, want %v", got, want)
	}
	got = snapVec(maths.V3(1.3, 2.2, -0.4), 0.5)
	want = maths.V3(1.0, 2.0, -0.5)
	if got != want {
		t.Fatalf("snapVec(0.5) = %v, want %v", got, want)
	}
	for _, entry := range editorPalette(PaletteTestPack(), "test") {

		size := entry.Info.Footprint
		if size.X <= 0 || size.Y <= 0 || size.Z <= 0 {
			t.Fatalf("%s preview size invalid: %v", entry.Key, size)
		}

	}

}

func TestEditorPlaceTileUsesFixedGridCell(t *testing.T) {

	lvl := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "t",
		Name:          "T",
		Environment:   levels.Environment{Ambient: levels.RGBColor{}},
		Rules:         &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Spawn:         levels.Spawn{Position: levels.Vec3{0, 0, 0}},
		Entities:      []levels.EntitySpec{},
		Tiles:         []levels.TileSpec{},
	}
	ed := &editorState{
		level:        lvl,
		selected:     -1,
		selectedTile: -1,
		placeDist:    2,
		cam: camera{
			position: maths.V3(1.2, 4.9, -0.2),
			yaw:      0,
			pitch:    0,
			speed:    12,
		},
	}
	ed.placeTile(levels.TileFloor)
	if len(ed.level.Tiles) != 1 {
		t.Fatalf("tiles = %d, want 1", len(ed.level.Tiles))
	}
	tile := ed.level.Tiles[0]
	if tile.Position != (levels.Vec3{1, 4, -3}) {
		t.Fatalf("tile position = %v, want cell min [1 4 -3]", tile.Position)
	}
	if tile.Rotation != (levels.Euler{}) {
		t.Fatalf("floor tile rotation = %v, want zero", tile.Rotation)
	}
	// Placing again on the same cell overwrites instead of stacking duplicates.
	ed.placeTile(levels.TileWall)
	if len(ed.level.Tiles) != 1 || ed.level.Tiles[0].Kind != levels.TileWall {
		t.Fatalf("same-cell overwrite failed: %+v", ed.level.Tiles)
	}
	// Ramps snap Y rotation to 90 degree steps.
	ed.cam.yaw = float32(math.Pi / 4)
	ed.placeTile(levels.TileRamp)
	if len(ed.level.Tiles) != 2 {
		t.Fatalf("tiles = %d, want 2", len(ed.level.Tiles))
	}
	ramp := ed.level.Tiles[1]
	if ramp.Kind != levels.TileRamp || math.Abs(float64(ramp.Rotation[1]-90)) > 1e-3 {
		t.Fatalf("ramp tile = %+v, want kind ramp and yaw 90", ramp)
	}

}

func TestEditorLightTileStacksWithSolidTile(t *testing.T) {

	lvl := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "lights",
		Name:          "Lights",
		Environment:   levels.Environment{Ambient: levels.RGBColor{}},
		Rules:         &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Spawn:         levels.Spawn{Position: levels.Vec3{0, 0, 0}},
		Entities:      []levels.EntitySpec{},
		Tiles:         []levels.TileSpec{},
	}
	ed := &editorState{
		level:        lvl,
		selected:     -1,
		selectedTile: -1,
		placeDist:    2,
		cam: camera{
			position: maths.V3(0.2, 1.2, 0.2),
			yaw:      0,
			pitch:    0,
			speed:    12,
		},
	}
	cell := levels.Vec3{0, 1, -2}
	ed.placeTile(levels.TileWall)
	ed.placeLightTile(levels.LightWarm, false)
	if len(ed.level.Tiles) != 2 {
		t.Fatalf("solid + hidden light tiles = %d, want 2", len(ed.level.Tiles))
	}
	for _, tile := range ed.level.Tiles {
		if tile.Position != cell {
			t.Fatalf("tile %s position = %v, want %v", tile.ID, tile.Position, cell)
		}
	}
	if ed.level.Tiles[0].Kind != levels.TileWall {
		t.Fatalf("solid tile was overwritten: %+v", ed.level.Tiles[0])
	}
	lightTile := ed.level.Tiles[1]
	if lightTile.Kind != levels.TileLight || lightTile.Light == nil || lightTile.Light.Type != levels.LightWarm || lightTile.Light.Visible {
		t.Fatalf("light tile = %+v", lightTile)
	}
	// Replacing the light on the same cell must not remove the solid tile.
	ed.placeLightTile(levels.LightCool, true)
	if len(ed.level.Tiles) != 2 {
		t.Fatalf("replacing light changed tile count: %d", len(ed.level.Tiles))
	}
	replaced := ed.level.Tiles[1]
	if replaced.Light == nil || replaced.Light.Type != levels.LightCool || replaced.Light.Visible == false {
		t.Fatalf("replaced light = %+v", replaced.Light)
	}
	// Replacing the solid block must preserve the attached light.
	ed.placeTile(levels.TileFloor)
	if len(ed.level.Tiles) != 2 {
		t.Fatalf("replacing solid changed tile count: %d", len(ed.level.Tiles))
	}
	if ed.level.Tiles[0].Kind != levels.TileFloor || ed.level.Tiles[1].Kind != levels.TileLight {
		t.Fatalf("tiles after solid replace: %+v", ed.level.Tiles)
	}

}

func TestKeen1VariantEditing(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	lib := levels.NewLibrary(t.TempDir(), levels.StoreResolver{Store: store})
	level, _, err := lib.Load("level01")
	if err != nil {
		t.Fatal(err)
	}
	level.Tiles = nil
	ed := &editorState{level: level, lib: lib, selected: -1, selectedTile: -1, placeDist: 3}
	ed.cam.yaw = math.Pi / 2
	for _, entry := range editorPalette(pack, "keen1") {
		if entry.Variant == "bridge_green" {
			ed.placeFromPalette(entry)
		}
	}
	if len(level.Tiles) != 1 || level.Tiles[0].Kind != levels.TilePlatform || level.Tiles[0].Rotation[1] != 90 {
		t.Fatalf("missing or misplaced bridge: %+v", level.Tiles)
	}
	ed.placeTile(levels.TileWall)
	if ed.level.Tiles[0].Variant != "" {
		t.Fatal("plain replacement retained a stale variant")
	}
	ed.undoAction()
	ed.placeDist++
	ed.cloneSelected()
	ed.undoAction()
	ed.redoAction()
	ed.save()
	saved, _, err := lib.Load("level01")
	if err != nil || len(saved.Tiles) != 2 || saved.Tiles[1].Variant != "bridge_green" {
		t.Fatalf("lost cloned bridge after redo and reload: %s, %v", ed.status, err)
	}
	saved.Tiles[0].Variant = "not_a_variant"
	if err := lib.Save(saved); err == nil {
		t.Fatal("saved an unknown variant")
	}

}

func TestEditorPaletteFiltersByStyle(t *testing.T) {

	pack := PaletteTestPack()
	palette := editorPalette(pack, "minimal")
	for _, entry := range palette {
		if entry.IsTile == true {
			t.Fatalf("minimal style palette should not contain tiles: %+v", entry)
		}
	}
	if len(palette) == 0 {
		t.Fatal("minimal style should still expose shared entity types")
	}

}
