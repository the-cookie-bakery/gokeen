package levels

import "gokeen/assets"
import "encoding/json"
import "testing"

func tileTestPack() *assets.Pack {

	p := assets.NewPack()
	for _, kind := range TileKinds() {

		mat := assets.MaterialID("test/material/tile/" + kind)
		p.Materials[mat] = assets.Material{ID: mat, Name: kind, BaseColor: [4]float32{1, 1, 1, 1}, Shininess: 16}

	}
	lights := map[string]assets.StyleLight{}
	for _, lt := range []string{LightWarm, LightCool, LightAlien} {

		mat := assets.MaterialID("test/material/light/" + lt)
		p.Materials[mat] = assets.Material{ID: mat, Name: lt, BaseColor: [4]float32{1, 1, 1, 1}, Shininess: 16}
		lights[lt] = assets.StyleLight{VisibleMaterial: mat}

	}
	tiles := map[string]assets.MaterialID{}
	for _, kind := range TileKinds() {

		if kind == TileLight {
			continue
		}
		tiles[kind] = assets.MaterialID("test/material/tile/" + kind)

	}
	p.Styles["test"] = assets.Style{
		FormatVersion: assets.StyleFormatVersion,
		ID:            "test",
		Name:          "Test",
		Series:        "test",
		Tiles:         tiles,
		Lights:        lights,
	}
	return p

}

func TestGridHelpers(t *testing.T) {

	if GridSize != 1.0 {
		t.Fatalf("grid size changed to %v; all levels assume one global dimension", GridSize)
	}
	if GridWorld(-4) == false || GridWorld(0) == false || GridWorld(12) == false || GridWorld(0.5) {
		t.Fatal("grid membership is inconsistent")
	}
	got := GridCellMin(Vec3{1.9, -0.1, -2.0}.Vector())
	if got.X != 1 || got.Y != -1 || got.Z != -2 {
		t.Fatalf("GridCellMin = %v", got)
	}
	if GridRotationY(0) == false || GridRotationY(90) == false || GridRotationY(-270) == false || GridRotationY(45) {
		t.Fatal("grid rotation check is inconsistent")
	}

}

func TestTilesValidateAndBuildMeshes(t *testing.T) {

	level := &Level{
		FormatVersion: FormatVersion,
		ID:            "tiles",
		Name:          "Tiles",
		Style:         "test",
		Environment:   Environment{Ambient: RGBColor{}},
		Rules:         &Rules{PogoAllowed: false, Runtime: RuntimeSession},
		Spawn:         Spawn{Position: Vec3{0, 1, 0}},
		Entities:      []EntitySpec{},
		Tiles: []TileSpec{
			{ID: "tile_floor_0001", Kind: TileFloor, Position: Vec3{0, 0, 0}, Rotation: Euler{}},
			{ID: "tile_ramp_0001", Kind: TileRamp, Position: Vec3{2, 0, 0}, Rotation: Euler{0, 90, 0}},
			{ID: "tile_wall_0001", Kind: TileWall, Position: Vec3{0, 1, 0}, Rotation: Euler{}},
		},
	}
	if err := level.Validate(fakeResolver{}, BuiltinRegistry()); err != nil {
		t.Fatalf("valid tiles rejected: %v", err)
	}
	visual, collision, hasTiles, err := BuildTileMeshes(level, tileTestPack())
	if err != nil {
		t.Fatal(err)
	}
	if hasTiles == false || len(visual.Vertices) == 0 || len(collision.Indices) == 0 || len(visual.Submeshes) < 3 {
		t.Fatalf("tile mesh incomplete: has=%v v=%d i=%d subs=%d", hasTiles, len(visual.Vertices), len(collision.Indices), len(visual.Submeshes))
	}
	for i, v := range visual.Vertices {
		if GridVecWorld(v.Position) == false {
			t.Fatalf("tile vertex %d off grid: %v", i, v.Position)
		}
	}

	bad := *level
	bad.Tiles = []TileSpec{{ID: "bad", Kind: TileFloor, Position: Vec3{0.5, 0, 0}, Rotation: Euler{}}}
	if err := bad.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("off-grid tile accepted")
	}
	bad.Tiles = []TileSpec{{ID: "bad", Kind: TileFloor, Position: Vec3{0, 0, 0}, Rotation: Euler{0, 45, 0}}}
	if err := bad.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("non-90-degree tile rotation accepted")
	}
	bad.Tiles = []TileSpec{{ID: "bad", Kind: "lava", Position: Vec3{0, 0, 0}, Rotation: Euler{}}}
	if err := bad.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("unknown tile kind accepted")
	}
	bad.Tiles = []TileSpec{{ID: "bad", Kind: TileLight, Position: Vec3{0, 0, 0}, Rotation: Euler{}}}
	if err := bad.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("light tile without light config accepted")
	}

}

func TestLightTileTransparentVsVisibleAndExtraction(t *testing.T) {

	makeLevel := func(visible bool) *Level {

		light := DefaultTileLight(LightWarm, visible)
		return &Level{
			FormatVersion: FormatVersion,
			ID:            "lights",
			Name:          "Lights",
			Style:         "test",
			Environment:   Environment{Ambient: RGBColor{}},
			Rules:         &Rules{PogoAllowed: false, Runtime: RuntimeSession},
			Spawn:         Spawn{Position: Vec3{0, 0, 0}},
			Entities:      []EntitySpec{},
			Tiles: []TileSpec{
				{ID: "solid", Kind: TileFloor, Position: Vec3{0, 0, 0}, Rotation: Euler{}},
				{ID: "light_1", Kind: TileLight, Position: Vec3{0, 0, 0}, Rotation: Euler{}, Light: &light},
			},
		}

	}

	hidden := makeLevel(false)
	if err := hidden.Validate(fakeResolver{}, BuiltinRegistry()); err != nil {
		t.Fatalf("hidden light level invalid: %v", err)
	}
	vis, col, has, err := BuildTileMeshes(hidden, tileTestPack())
	if err != nil {
		t.Fatal(err)
	}
	if has == false || len(vis.Submeshes) != 1 || len(col.Indices) != 36 {
		t.Fatalf("hidden light changed meshes: has=%v subs=%d collision=%d", has, len(vis.Submeshes), len(col.Indices))
	}
	if len(vis.Submeshes) != 1 || vis.Submeshes[0].Material != "test/material/tile/floor" {
		t.Fatalf("hidden light rendered unexpected materials: %+v", vis.Submeshes)
	}

	visible := makeLevel(true)
	if err := visible.Validate(fakeResolver{}, BuiltinRegistry()); err != nil {
		t.Fatalf("visible light level invalid: %v", err)
	}
	vis, col, has, err = BuildTileMeshes(visible, tileTestPack())
	if err != nil {
		t.Fatal(err)
	}
	if has == false || len(vis.Submeshes) != 2 || len(col.Indices) != 36 {
		t.Fatalf("visible light mesh mismatch: has=%v subs=%d collision=%d", has, len(vis.Submeshes), len(col.Indices))
	}
	sawLamp := false
	for _, sub := range vis.Submeshes {
		if sub.Material == "test/material/light/warm" {
			sawLamp = true
		}
	}
	if sawLamp == false {
		t.Fatalf("visible warm light missing lamp submesh: %+v", vis.Submeshes)
	}

	sources := TileLightSources(visible)
	if len(sources) != 1 || sources[0].ID != "light_1" || sources[0].Light.Type != LightWarm || sources[0].Light.Visible != true {
		t.Fatalf("light sources = %+v", sources)
	}
	if sources[0].Position.X != 0.5 || sources[0].Position.Y != 0.5 || sources[0].Position.Z != 0.5 {
		t.Fatalf("light cell-center position = %v", sources[0].Position)
	}

}

func TestOffGridEntityAndSpawnRejected(t *testing.T) {

	base := Level{
		FormatVersion: FormatVersion,
		ID:            "gridcheck",
		Name:          "Grid Check",
		Style:         "test",
		Environment:   Environment{Ambient: RGBColor{}},
		Rules:         &Rules{PogoAllowed: false, Runtime: RuntimeSession},
		Spawn:         Spawn{Position: Vec3{0, 1, 0}},
		Entities: []EntitySpec{{
			ID: "keenspawn", Type: "keen_spawn",
			Transform:  TransformSpec{Position: Vec3{0, 1, 0}},
			Properties: json.RawMessage(`{"slot":1}`),
		}},
	}
	if err := base.Validate(fakeResolver{}, BuiltinRegistry()); err != nil {
		t.Fatalf("base level invalid: %v", err)
	}
	offSpawn := base
	offSpawn.Spawn.Position = Vec3{0.5, 1, 0}
	if err := offSpawn.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("off-grid spawn accepted")
	}
	offEntity := base
	offEntity.Entities = append([]EntitySpec(nil), base.Entities...)
	offEntity.Entities[0].Transform.Position = Vec3{0, 1.25, 0}
	if err := offEntity.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("off-grid entity accepted")
	}

}
