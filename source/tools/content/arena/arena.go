// Package arena builds the first-party practice arena. The layout is authored
// as a compact list of convex box and ramp brushes, then compiled into one
// visual mesh, one collision mesh, procedural materials, and a level document.
package arena

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gokeen/assets"
	"gokeen/engine/mathematics"
	"gokeen/levels"
)

type Slot string

const (
	SlotFloor    Slot = "floor"
	SlotHigh     Slot = "high"
	SlotRamp     Slot = "ramp"
	SlotWall     Slot = "wall"
	SlotCover    Slot = "cover"
	SlotTunnel   Slot = "tunnel"
	SlotOverlook Slot = "overlook"
	SlotSpawn    Slot = "spawn"
	SlotBorder   Slot = "border"
)

type HighSide int

const (
	HighNone HighSide = iota
	HighNegX
	HighPosX
	HighNegZ
	HighPosZ
)

type primitive struct {
	kind string
	slot Slot
	min  maths.Vec3
	max  maths.Vec3
	high HighSide
}

type materialSpec struct {
	slot  Slot
	color [4]float32
	spec  [3]float32
	shine float32
	tile  int
}

var materialSpecs = []materialSpec{
	{SlotFloor, [4]float32{0.36, 0.41, 0.48, 1}, [3]float32{0.18, 0.18, 0.18}, 24, 2},
	{SlotHigh, [4]float32{0.58, 0.46, 0.30, 1}, [3]float32{0.18, 0.16, 0.12}, 20, 2},
	{SlotRamp, [4]float32{0.28, 0.55, 0.60, 1}, [3]float32{0.18, 0.22, 0.22}, 28, 2},
	{SlotWall, [4]float32{0.52, 0.34, 0.34, 1}, [3]float32{0.16, 0.12, 0.12}, 18, 2},
	{SlotCover, [4]float32{0.82, 0.58, 0.18, 1}, [3]float32{0.25, 0.20, 0.10}, 28, 2},
	{SlotTunnel, [4]float32{0.36, 0.28, 0.56, 1}, [3]float32{0.14, 0.12, 0.20}, 18, 2},
	{SlotOverlook, [4]float32{0.30, 0.56, 0.34, 1}, [3]float32{0.14, 0.18, 0.14}, 22, 2},
	{SlotSpawn, [4]float32{0.68, 0.28, 0.24, 1}, [3]float32{0.20, 0.12, 0.12}, 20, 2},
	{SlotBorder, [4]float32{0.20, 0.22, 0.27, 1}, [3]float32{0.10, 0.10, 0.12}, 16, 2},
}

const (
	TextureGrid   assets.TextureID = "tex_arena_grid"
	VisualMesh    assets.MeshID    = "arena_visual"
	CollisionMesh assets.MeshID    = "arena_collision"
	LevelID       levels.LevelID   = "arena"
)

func MaterialID(slot Slot) assets.MaterialID {
	return assets.MaterialID("mat_arena_" + string(slot))
}

// MaterialOrder returns the deterministic submesh order used for the arena
// meshes. The pack writer also sorts assets, so this order only affects the
// merged vertex/index layout.
func MaterialOrder() []Slot {
	out := make([]Slot, len(materialSpecs))
	for i, spec := range materialSpecs {
		out[i] = spec.slot
	}
	return out
}

func sortedBounds(x0, y0, z0, x1, y1, z1 float32) (maths.Vec3, maths.Vec3) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	if z0 > z1 {
		z0, z1 = z1, z0
	}
	return maths.V3(x0, y0, z0), maths.V3(x1, y1, z1)
}

func box(slot Slot, x0, y0, z0, x1, y1, z1 float32) primitive {
	min, max := sortedBounds(x0, y0, z0, x1, y1, z1)
	return primitive{kind: "box", slot: slot, min: min, max: max}
}

func ramp(slot Slot, x0, y0, z0, x1, y1, z1 float32, high HighSide) primitive {
	min, max := sortedBounds(x0, y0, z0, x1, y1, z1)
	return primitive{kind: "ramp", slot: slot, min: min, max: max, high: high}
}

// BuildWorld describes the arena geometry. Coordinates are metres, X runs
// from the Keen high ground (-X) to the alien high ground (+X), Z is width,
// and Y is up. The layout is symmetric under a 180 degree rotation about Y
// (and in fact under both X and Z reflections) so neither side has a geometric
// advantage.
func BuildWorld() []primitive {
	var out []primitive
	add := func(p primitive) { out = append(out, p) }

	// Ground plane and perimeter walls. Walls rise well above any jump height.
	add(box(SlotFloor, -38, -0.5, -16, 38, 0, 16))
	add(box(SlotBorder, -38.5, -0.5, -16, -38, 12, 16))
	add(box(SlotBorder, 38, -0.5, -16, 38.5, 12, 16))
	add(box(SlotBorder, -38.5, -0.5, -16.5, 38.5, 12, -16))
	add(box(SlotBorder, -38.5, -0.5, 16, 38.5, 12, 16.5))

	// High-ground terraces and their protected rear spawn alcoves.
	for _, side := range []float32{-1, 1} {
		add(box(SlotHigh, side*38, 0, -16, side*24, 4, 16))
		add(box(SlotSpawn, side*34, 4, -6, side*33, 8.5, 6))
		// Low cover crates on the terrace, on both sides of the spawn screen exit.
		for _, zs := range []float32{-1, 1} {
			z0, z1 := zs*7, zs*9
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			x0, x1 := side*29, side*27
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			add(box(SlotCover, x0, 4, z0, x1, 5.2, z1))
		}

		// Two wide ramps from each terrace to the middle floor. The high edge
		// meets the terrace front at |X| = 24; the ramp runs 9 m into the middle.
		for _, zs := range []float32{-1, 1} {
			z0, z1 := zs*5, zs*10
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			if side < 0 {
				add(ramp(SlotRamp, -24, 0, z0, -15, 4, z1, HighNegX))
			} else {
				add(ramp(SlotRamp, 15, 0, z0, 24, 4, z1, HighPosX))
			}
		}

		// Exposed central overlook projecting from each high ground. Supports
		// leave the space beneath open for movement.
		ox0, ox1 := side*18, side*24
		if ox0 > ox1 {
			ox0, ox1 = ox1, ox0
		}
		add(box(SlotOverlook, ox0, 3.6, -2.2, ox1, 4, 2.2))
		sx0, sx1 := side*18.2, side*19.0
		if sx0 > sx1 {
			sx0, sx1 = sx1, sx0
		}
		add(box(SlotWall, sx0, 0, -2.2, sx1, 3.6, -1.4))
		add(box(SlotWall, sx0, 0, 1.4, sx1, 3.6, 2.2))
	}

	// Central covered tunnel running through the middle of the map. Gaps in
	// both side walls create windows/exits into the surrounding cover maze.
	add(box(SlotTunnel, -8, 4.2, -3, 8, 4.8, 3))
	wallSpans := [][2]float32{{-8, -5.5}, {-1.75, 1.75}, {5.5, 8}}
	for _, span := range wallSpans {
		add(box(SlotTunnel, span[0], 0, 2.5, span[1], 4.2, 3.0))
		add(box(SlotTunnel, span[0], 0, -3.0, span[1], 4.2, -2.5))
	}

	// Cover maze around the central tunnel: four low crates and four taller
	// wall slabs, mirrored into all four quadrants.
	for _, xs := range []float32{-1, 1} {
		for _, zs := range []float32{-1, 1} {
			x0, x1 := xs*5, xs*7
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			z0, z1 := zs*5.5, zs*7.5
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			add(box(SlotCover, x0, 0, z0, x1, 1.3, z1))

			x0, x1 = xs*10, xs*11
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			z0, z1 = zs*5, zs*8.5
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			add(box(SlotWall, x0, 0, z0, x1, 3.6, z1))
		}
	}

	// Side tunnels along both long edges. Their outer wall is the perimeter
	// wall; inner wall segments leave several wide openings into the maze.
	innerSpans := [][2]float32{{-20, -14}, {-9, -4}, {0, 5}, {10, 20}}
	for _, zs := range []float32{-1, 1} {
		z0, z1 := zs*11, zs*11.5
		if z0 > z1 {
			z0, z1 = z1, z0
		}
		for _, span := range innerSpans {
			add(box(SlotTunnel, span[0], 0, z0, span[1], 4.2, z1))
		}
		rz0, rz1 := zs*11, zs*16.5
		if rz0 > rz1 {
			rz0, rz1 = rz1, rz0
		}
		add(box(SlotTunnel, -20, 4.2, rz0, 20, 4.8, rz1))
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].slot != out[j].slot {
			return out[i].slot < out[j].slot
		}
		if out[i].kind != out[j].kind {
			return out[i].kind < out[j].kind
		}
		if out[i].min.X != out[j].min.X {
			return out[i].min.X < out[j].min.X
		}
		if out[i].min.Z != out[j].min.Z {
			return out[i].min.Z < out[j].min.Z
		}
		return out[i].min.Y < out[j].min.Y
	})
	return out
}

// AddToPack inserts the arena meshes, materials, and procedural texture into
// an existing runtime pack. The meshes are generated in memory; callers that
// need editable sources should also export them with gltf.ExportMesh.
func AddToPack(p *assets.Pack) error {
	if p == nil {
		return fmt.Errorf("nil pack")
	}
	// The grid texture gives every arena surface a readable scale reference.
	p.Textures[TextureGrid] = assets.Texture{
		ID: TextureGrid, Name: "arena grid", Width: 64, Height: 64,
		Format: assets.TextureFormatRGBA8, Data: gridTexturePixels(64),
	}
	for _, spec := range materialSpecs {
		p.Materials[MaterialID(spec.slot)] = assets.Material{
			ID: MaterialID(spec.slot), Name: "arena " + string(spec.slot),
			BaseColor: spec.color, Specular: spec.spec, Shininess: spec.shine,
			Layers: []assets.MaterialLayer{{Texture: TextureGrid, UVSet: 0, Blend: assets.BlendReplace}},
		}
	}
	b := newMeshBuilder()
	for _, prim := range BuildWorld() {
		if prim.kind == "box" {
			b.addBox(prim.slot, prim.min, prim.max)
		} else {
			b.addRamp(prim.slot, prim.min, prim.max, prim.high)
		}
	}
	visual, collision, err := buildMeshes(b, VisualMesh, CollisionMesh)
	if err != nil {
		return err
	}
	p.Meshes[VisualMesh] = visual
	p.Meshes[CollisionMesh] = collision
	return nil
}

func gridTexturePixels(size int) []byte {
	data := make([]byte, 0, size*size*4)
	cell := size / 4
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			v := byte(232)
			if (x/cell+y/cell)%2 == 1 {
				v = 216
			}
			if x%cell == 0 || y%cell == 0 {
				v = 150
			} else if x%cell == 1 || y%cell == 1 {
				v = 250
			}
			data = append(data, v, v, v, 255)
		}
	}
	return data
}

func vec3(v [3]float32) levels.Vec3 { return levels.Vec3{v[0], v[1], v[2]} }

func spawnEntity(id, typ string, pos [3]float32) levels.EntitySpec {
	return levels.EntitySpec{
		ID: id, Type: typ,
		Transform:  levels.TransformSpec{Position: vec3(pos)},
		Properties: json.RawMessage(`{}`),
	}
}

// BuildLevel returns the embedded arena level document. Rules are explicit:
// pogo is disabled on this level.
func BuildLevel() *levels.Level {
	// Slots are side by side in the spawn alcove so co-op players do not stand
	// inside each other's first-person view. Slot 0 is the default single-player
	// spawn and is the first entry.
	keenSpawns := [][3]float32{
		{-36.8, 4.05, -1.5}, {-35.2, 4.05, -1.5},
		{-36.8, 4.05, 1.5}, {-35.2, 4.05, 1.5},
	}
	yorpSpawns := [][3]float32{
		{36.5, 4.05, -3.5}, {36.5, 4.05, 0}, {36.5, 4.05, 3.5},
		{18.5, 0.05, 13.8}, {17.0, 0.05, 14.4}, {18.5, 0.05, -13.8}, {17.0, 0.05, -14.4},
		{6.8, 0.05, 0.8}, {6.8, 0.05, -0.8},
	}
	// Forward tunnel markers come first so the initial Gargs contest the middle
	// early; later respawns rotate back through the nest markers.
	gargSpawns := [][3]float32{
		{18.2, 0.05, 13.75}, {18.2, 0.05, -13.75},
		{36.5, 4.05, -2}, {36.5, 4.05, 2}, {35.2, 4.05, 0},
	}
	var entities []levels.EntitySpec
	for i, p := range keenSpawns {
		entities = append(entities, spawnEntity(fmt.Sprintf("keen_spawn_%02d", i+1), "keen_spawn", p))
	}
	for i, p := range yorpSpawns {
		entities = append(entities, spawnEntity(fmt.Sprintf("yorp_spawn_%02d", i+1), "yorp_spawn", p))
	}
	for i, p := range gargSpawns {
		entities = append(entities, spawnEntity(fmt.Sprintf("garg_spawn_%02d", i+1), "garg_spawn", p))
	}
	return &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            LevelID,
		Name:          "Practice Arena",
		Metadata: levels.Metadata{
			Author: "gokeen",
			Notes:  "Symmetric team arena: high grounds at both ends, side tunnels, central tunnel, and a cover maze.",
			Tags:   []string{"arena", "team"},
		},
		Environment: levels.Environment{
			Ambient: levels.RGB{0.30, 0.32, 0.36},
			Sun: &levels.Sun{
				Direction: levels.Vec3{-0.45, -1, 0.3},
				Color:     levels.RGB{1.0, 0.96, 0.88},
				Intensity: 1.05,
			},
		},
		Rules: &levels.Rules{PogoAllowed: false},
		Geometry: []levels.GeometryInstance{{
			ID:        "static",
			Mesh:      string(VisualMesh),
			Collision: string(CollisionMesh),
			Transform: levels.TransformSpec{Position: levels.Vec3{}, Rotation: levels.Euler{}},
		}},
		Spawn: levels.Spawn{
			Position: vec3(keenSpawns[0]),
			// Face along the spawn alcove toward its -Z exit; the spawn-screen
			// wall is on the player's right, so the first view is not a wall.
			Rotation: levels.Euler{0, 0, 0},
		},
		Entities: entities,
		Lights:   []levels.LightSpec{},
		Triggers: []levels.TriggerSpec{},
	}
}

func WriteLevel(path string, resolver levels.AssetResolver) error {
	lvl := BuildLevel()
	if err := lvl.Validate(resolver, nil); err != nil {
		return fmt.Errorf("arena level is invalid: %w", err)
	}
	data, err := json.MarshalIndent(lvl, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
