package levels

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "encoding/json"
import "testing"

func TestKeenTileKindsBuildVisualCollisionAndVolumes(t *testing.T) {

	level := &Level{
		FormatVersion: FormatVersion,
		ID:            "keen_tiles",
		Name:          "Keen Tiles",
		Style:         "test",
		Environment:   Environment{Ambient: RGBColor{}},
		Rules:         &Rules{PogoAllowed: false, Runtime: RuntimeSession},
		Spawn:         Spawn{Position: Vec3{0, 1, 0}},
		Entities:      []EntitySpec{},
		Tiles: []TileSpec{
			{ID: "floor", Kind: TileFloor, Position: Vec3{0, 0, 0}, Rotation: Euler{}},
			{ID: "hazard", Kind: TileHazard, Position: Vec3{2, 0, 0}, Rotation: Euler{}},
			{ID: "platform", Kind: TilePlatform, Position: Vec3{4, 0, 0}, Rotation: Euler{}},
			{ID: "pole", Kind: TilePole, Position: Vec3{6, 0, 0}, Rotation: Euler{}},
		},
	}
	if err := level.Validate(fakeResolver{}, BuiltinRegistry()); err != nil {
		t.Fatalf("valid keen tiles rejected: %v", err)
	}
	visual, collision, hasTiles, err := BuildTileMeshes(level, tileTestPack())
	if err != nil {
		t.Fatal(err)
	}
	// Hazard and pole are visual-only; only floor and platform contribute collision.
	if hasTiles == false || len(visual.Vertices) == 0 || len(collision.Indices) != 72 {
		t.Fatalf("tile meshes: has=%v visual=%d collisionIndices=%d", hasTiles, len(visual.Vertices), len(collision.Indices))
	}
	// Hazard full cell and platform slab must render.
	if len(visual.Submeshes) != 4 {
		t.Fatalf("visual submeshes = %d, want 4", len(visual.Submeshes))
	}
	sawPlatformSlab := false
	for _, v := range collision.Vertices {
		if v.Position.X >= 4 && v.Position.X <= 5 && v.Position.Y >= 0.74 && v.Position.Y <= 1.0 {

			sawPlatformSlab = true
			break

		}
	}
	if sawPlatformSlab == false {
		t.Fatal("platform collision does not occupy the thin top slab")
	}
	hazards := HazardTileVolumes(level)
	if len(hazards) != 1 || hazards[0].ID != "hazard" || hazards[0].Min != (maths.Vec3{X: 2, Y: 0, Z: 0}) || hazards[0].Max != (maths.Vec3{X: 3, Y: 1, Z: 1}) {
		t.Fatalf("hazard volumes = %+v", hazards)
	}
	poles := PoleTileVolumes(level)
	if len(poles) != 1 || poles[0].ID != "pole" || poles[0].Min != (maths.Vec3{X: 6, Y: 0, Z: 0}) || poles[0].Max != (maths.Vec3{X: 7, Y: 1, Z: 1}) {
		t.Fatalf("pole volumes = %+v", poles)
	}

}

func TestKeen1VariantPlacementAndCollision(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		kind, variant string
		min, max      maths.Vec3
	}{
		{TileWall, "pyramid_cyan", maths.V3(-3, 1, 2), maths.V3(-2, 2, 3)},
		{TilePlatform, "bridge_red", maths.V3(-3, 1.75, 2), maths.V3(-2, 2, 3)},
		{TileCover, "beam_diamond", maths.V3(-2.77, 1, 2), maths.V3(-2.23, 1.5, 3)},
	} {

		level := &Level{Style: "keen1", Tiles: []TileSpec{{
			Kind: tc.kind, Variant: tc.variant, Position: Vec3{-3, 1, 2}, Rotation: Euler{0, 90, 0},
		}}}
		visual, solid, ok, err := BuildTileMeshes(level, pack)
		if err != nil || ok == false || len(visual.Submeshes) < 2 || len(solid.Indices) != 36 {
			t.Fatalf("%s: expected authored materials and one collision box: %v", tc.variant, err)
		}
		for _, m := range []assets.Mesh{visual, solid} {
			if m.Bounds.Min.Distance(tc.min) > .0001 || m.Bounds.Max.Distance(tc.max) > .0001 {
				t.Fatalf("%s: unexpected rotated bounds %v", tc.variant, m.Bounds)
			}
		}
		level.Tiles[0].Kind = TileFire
		if _, _, _, err := BuildTileMeshes(level, pack); err == nil {
			t.Fatalf("accepted %s as a fire trigger", tc.variant)
		}

	}

}

func TestPackedHazardBlocks(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{TileFire, TileWater, TilePatPat} {

		lvl := &Level{Style: "keen1", Tiles: []TileSpec{{Kind: kind, Position: Vec3{-3, 1, 2}, Rotation: Euler{0, 90, 0}}}}
		mesh, solid, ok, err := BuildTileMeshes(lvl, pack)
		if err != nil || ok == false || len(mesh.Submeshes) < 2 || len(solid.Indices) > 0 {
			t.Fatalf("%s: expected multi-material trigger mesh, got %v", kind, err)
		}
		volumes := HazardTileVolumes(lvl)
		if len(volumes) != 1 || mesh.Bounds.Min.Distance(volumes[0].Min) > .0001 || mesh.Bounds.Max.Distance(volumes[0].Max) > .0001 {
			t.Fatalf("%s: rotated mesh %v does not fill cell %v", kind, mesh.Bounds, volumes)
		}

	}

}

func TestKeen1TerrainJoinsAndOcclusion(t *testing.T) {

	cells := TileNeighbors{{1, 0, 0}: "auto_mars", {0, 0, -1}: "auto_mars"}
	tile := TileSpec{Kind: TileFloor, Variant: "auto_mars"}
	if got := cells.Resolve(tile); got.Variant != "mars_rock_corner" || got.Rotation[1] != 0 {
		t.Fatalf("unexpected exposed corner: %+v", got)
	}
	cells[Vec3{-1, 0, 0}] = "auto_mars"
	if got := cells.Resolve(tile); got.Variant != "mars_rock_edge" {
		t.Fatalf("unexpected exposed edge: %+v", got)
	}
	cells[Vec3{0, 1, 0}] = "auto_mars"
	if got := cells.Resolve(tile); got.Variant != "mars_rock" {
		t.Fatalf("unexpected buried terrain: %+v", got)
	}
	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	level := &Level{Style: "keen1", Tiles: []TileSpec{
		{Kind: TileFloor, Variant: "mars_rock_top"},
		{Kind: TileFloor, Variant: "mars_rock_top", Position: Vec3{1, 0, 0}, Rotation: Euler{0, 90, 0}},
		{Kind: TileLight, Position: Vec3{1, 0, 0}},
	}}
	visual, solid, _, err := BuildTileMeshes(level, pack)
	if err != nil || len(visual.Indices) != 60 || len(solid.Indices) != 72 {
		t.Fatalf("only two internal visual faces should be hidden: %d / %d, %v", len(visual.Indices), len(solid.Indices), err)
	}

}

func TestKeen1RampAndSpikeCollision(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	level := &Level{Style: "keen1", Tiles: []TileSpec{{Kind: TileRamp, Variant: "mars_rock_ramp"}}}
	for yaw := 0; yaw < 360; yaw += 90 {

		level.Tiles[0].Rotation[1] = float32(yaw)
		visual, solid, _, err := BuildTileMeshes(level, pack)
		if err != nil || len(solid.Vertices) == 0 {
			t.Fatalf("ramp yaw %d: %v", yaw, err)
		}
		for _, v := range visual.Vertices {

			found := false
			for _, c := range solid.Vertices {
				if v.Position.Distance(c.Position) < .0001 {
					found = true
				}
			}
			if found == false {
				t.Fatalf("ramp yaw %d: visual vertex %v not on collider", yaw, v.Position)
			}

		}

	}
	level.Tiles[0] = TileSpec{Kind: TileHazard, Variant: "spikes"}
	visual, solid, _, err := BuildTileMeshes(level, pack)
	if err != nil || len(visual.Indices) == 0 || len(solid.Indices) != 0 || len(HazardTileVolumes(level)) != 1 {
		t.Fatalf("expected non-solid visible spike trigger: %v", err)
	}

}

func TestKeenEntityValidation(t *testing.T) {

	base := func(entities []EntitySpec) *Level {
		return &Level{
			FormatVersion: FormatVersion,
			ID:            "keen_entities",
			Name:          "Keen Entities",
			Style:         "keen1",
			Environment:   Environment{Ambient: RGBColor{}},
			Rules:         &Rules{PogoAllowed: true, Runtime: RuntimeSession},
			Spawn:         Spawn{Position: Vec3{0, 1, 0}},
			Entities:      entities,
			Tiles:         []TileSpec{},
		}
	}
	entity := func(id, typ string, props any) EntitySpec {

		raw, _ := json.Marshal(props)
		return EntitySpec{
			ID: id, Type: typ,
			Transform:  TransformSpec{Position: Vec3{2, 0, 0}, Rotation: Euler{}},
			Properties: json.RawMessage(raw),
		}

	}
	valid := base([]EntitySpec{
		entity("door_1", "key_door", KeyDoorProps{VolumeProps: VolumeProps{Size: &Vec3{1, 3, 1}}, Key: "blue"}),
		entity("elev_1", "elevator", ElevatorProps{VolumeProps: VolumeProps{Size: &Vec3{2, 1, 2}}, TargetPosition: Vec3{2, 3, 0}, Speed: 2, Wait: 0.5}),
		entity("sw_1", "switch", SwitchProps{VolumeProps: VolumeProps{Size: &Vec3{1, 2, 1}}, Link: "door_1", Cooldown: 0.25}),
	})
	if err := valid.Validate(fakeResolver{}, BuiltinRegistry()); err != nil {
		t.Fatalf("valid keen entities rejected: %v", err)
	}
	badKey := base([]EntitySpec{
		entity("door_1", "key_door", KeyDoorProps{VolumeProps: VolumeProps{Size: &Vec3{1, 3, 1}}, Key: "purple"}),
	})
	if err := badKey.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("invalid key color accepted")
	}
	badLink := base([]EntitySpec{
		entity("sw_1", "switch", SwitchProps{VolumeProps: VolumeProps{Size: &Vec3{1, 2, 1}}, Link: "missing"}),
	})
	if err := badLink.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("dangling switch link accepted")
	}
	badTarget := base([]EntitySpec{
		entity("exit_1", "level_exit", ExitProps{VolumeProps: VolumeProps{Size: &Vec3{1, 3, 1}}, TargetLevel: "next"}),
		entity("sw_1", "switch", SwitchProps{VolumeProps: VolumeProps{Size: &Vec3{1, 2, 1}}, Link: "exit_1"}),
	})
	if err := badTarget.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("switch linked to unsupported entity accepted")
	}
	badElevator := base([]EntitySpec{
		entity("elev_1", "elevator", ElevatorProps{VolumeProps: VolumeProps{Size: &Vec3{2, 1, 2}}, TargetPosition: Vec3{2.5, 3, 0}}),
	})
	if err := badElevator.Validate(fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("off-grid elevator target accepted")
	}

}
