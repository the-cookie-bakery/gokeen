// Package arena builds the first-party practice arena. The layout is authored
// as a compact list of convex box and ramp brushes, then compiled into separate
// visual block/prop meshes, one collision mesh, procedural materials, and a
// level document.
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
	SlotFloor     Slot = "floor"
	SlotHigh      Slot = "high"
	SlotRamp      Slot = "ramp"
	SlotWall      Slot = "wall"
	SlotCover     Slot = "cover"
	SlotTunnel    Slot = "tunnel"
	SlotOverlook  Slot = "overlook"
	SlotSpawn     Slot = "spawn"
	SlotBorder    Slot = "border"
	SlotLampWarm  Slot = "lamp_warm"
	SlotLampCool  Slot = "lamp_cool"
	SlotLampAlien Slot = "lamp_alien"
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
	kind       string
	slot       Slot
	min        maths.Vec3
	max        maths.Vec3
	high       HighSide
	visualOnly bool
}

type materialSpec struct {
	slot     Slot
	color    [4]float32
	spec     [3]float32
	shine    float32
	tile     int
	emissive [3]float32
	texture  assets.TextureID
}

var materialSpecs = []materialSpec{
	{SlotFloor, [4]float32{0.36, 0.41, 0.48, 1}, [3]float32{0.18, 0.18, 0.18}, 24, 2, [3]float32{}, "arena/texture/tile/grid"},
	{SlotHigh, [4]float32{0.58, 0.46, 0.30, 1}, [3]float32{0.18, 0.16, 0.12}, 20, 2, [3]float32{}, "arena/texture/tile/panel"},
	{SlotRamp, [4]float32{0.28, 0.55, 0.60, 1}, [3]float32{0.18, 0.22, 0.22}, 28, 2, [3]float32{}, "arena/texture/tile/grid"},
	{SlotWall, [4]float32{0.52, 0.34, 0.34, 1}, [3]float32{0.16, 0.12, 0.12}, 18, 2, [3]float32{}, "arena/texture/tile/panel"},
	{SlotCover, [4]float32{0.82, 0.58, 0.18, 1}, [3]float32{0.25, 0.20, 0.10}, 28, 2, [3]float32{}, "arena/texture/tile/hazard"},
	{SlotTunnel, [4]float32{0.36, 0.28, 0.56, 1}, [3]float32{0.14, 0.12, 0.20}, 18, 2, [3]float32{0.03, 0.02, 0.06}, "arena/texture/tile/ribs"},
	{SlotOverlook, [4]float32{0.30, 0.56, 0.34, 1}, [3]float32{0.14, 0.18, 0.14}, 22, 2, [3]float32{}, "arena/texture/tile/panel"},
	{SlotSpawn, [4]float32{0.68, 0.28, 0.24, 1}, [3]float32{0.20, 0.12, 0.12}, 20, 2, [3]float32{}, "arena/texture/tile/hazard"},
	{SlotBorder, [4]float32{0.20, 0.22, 0.27, 1}, [3]float32{0.10, 0.10, 0.12}, 16, 2, [3]float32{}, "arena/texture/tile/plain"},
	{SlotLampWarm, [4]float32{0.98, 0.82, 0.52, 1}, [3]float32{0.25, 0.22, 0.16}, 32, 2, [3]float32{2.4, 1.65, 0.65}, "arena/texture/tile/plain"},
	{SlotLampCool, [4]float32{0.36, 0.86, 1.0, 1}, [3]float32{0.22, 0.28, 0.3}, 32, 2, [3]float32{0.55, 1.65, 2.3}, "arena/texture/tile/plain"},
	{SlotLampAlien, [4]float32{0.72, 0.4, 1.0, 1}, [3]float32{0.25, 0.2, 0.3}, 32, 2, [3]float32{1.55, 0.55, 2.4}, "arena/texture/tile/plain"},
}

const (
	TextureGrid   assets.TextureID = "arena/texture/tile/grid"
	CollisionMesh assets.MeshID    = "arena/mesh/level/collision"
	LevelID       levels.LevelID   = "arena"
)

// VisualAsset describes one editable arena visual source. Each asset is
// compiled into its own pack mesh and exported to its own source directory.
type VisualAsset struct {
	Name     string
	Dir      string
	Category string
	MeshID   assets.MeshID
	slot     Slot
}

var visualAssets = []VisualAsset{
	{Name: "floor", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/floor", slot: SlotFloor},
	{Name: "high", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/high", slot: SlotHigh},
	{Name: "ramp", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/ramp", slot: SlotRamp},
	{Name: "wall", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/wall", slot: SlotWall},
	{Name: "cover", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/cover", slot: SlotCover},
	{Name: "tunnel", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/tunnel", slot: SlotTunnel},
	{Name: "overlook", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/overlook", slot: SlotOverlook},
	{Name: "spawn", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/spawn", slot: SlotSpawn},
	{Name: "border", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/border", slot: SlotBorder},
	{Name: "light-cool", Dir: "props", Category: "prop", MeshID: "arena/mesh/prop/light_cool", slot: SlotLampCool},
	{Name: "light-alien", Dir: "props", Category: "prop", MeshID: "arena/mesh/prop/light_alien", slot: SlotLampAlien},
	{Name: "skyline", Dir: "props", Category: "prop", MeshID: "arena/mesh/prop/skyline", slot: SlotBorder},
}

// VisualAssets returns the deterministic list of arena visual assets.
func VisualAssets() []VisualAsset {
	return append([]VisualAsset(nil), visualAssets...)
}

func visualAssetName(p primitive) string {
	if p.slot == SlotBorder && p.visualOnly {
		return "skyline"
	}
	switch p.slot {
	case SlotLampCool:
		return "light-cool"
	case SlotLampAlien:
		return "light-alien"
	default:
		return string(p.slot)
	}
}

func MaterialID(slot Slot) assets.MaterialID {
	switch slot {
	case SlotLampWarm:
		return "arena/material/light/warm"
	case SlotLampCool:
		return "arena/material/light/cool"
	case SlotLampAlien:
		return "arena/material/light/alien"
	default:
		return assets.MaterialID("arena/material/tile/" + string(slot))
	}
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

	// Ground plane and perimeter walls. Every coordinate is an integer
	// multiple of levels.GridSize (1 m) so the arena shares the global grid.
	add(box(SlotFloor, -38, -1, -16, 38, 0, 16))
	add(box(SlotBorder, -39, -1, -16, -38, 12, 16))
	add(box(SlotBorder, 38, -1, -16, 39, 12, 16))
	add(box(SlotBorder, -39, -1, -17, 39, 12, -16))
	add(box(SlotBorder, -39, -1, 16, 39, 12, 17))

	// High-ground terraces and their protected rear spawn alcoves.
	for _, side := range []float32{-1, 1} {
		add(box(SlotHigh, side*38, 0, -16, side*24, 4, 16))
		add(box(SlotSpawn, side*34, 4, -6, side*33, 8, 6))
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
			add(box(SlotCover, x0, 4, z0, x1, 5, z1))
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
		add(box(SlotOverlook, ox0, 3, -2, ox1, 4, 2))
		sx0, sx1 := side*18, side*19
		if sx0 > sx1 {
			sx0, sx1 = sx1, sx0
		}
		add(box(SlotWall, sx0, 0, -2, sx1, 3, -1))
		add(box(SlotWall, sx0, 0, 1, sx1, 3, 2))
	}

	// Central covered tunnel running through the middle of the map. Gaps in
	// both side walls create windows/exits into the surrounding cover maze.
	add(box(SlotTunnel, -8, 4, -3, 8, 5, 3))
	wallSpans := [][2]float32{{-8, -6}, {-2, 2}, {6, 8}}
	for _, span := range wallSpans {
		add(box(SlotTunnel, span[0], 0, 2, span[1], 4, 3))
		add(box(SlotTunnel, span[0], 0, -3, span[1], 4, -2))
	}

	// Cover maze around the central tunnel: four low crates and four taller
	// wall slabs, mirrored into all four quadrants.
	for _, xs := range []float32{-1, 1} {
		for _, zs := range []float32{-1, 1} {
			x0, x1 := xs*5, xs*7
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			z0, z1 := zs*5, zs*7
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			add(box(SlotCover, x0, 0, z0, x1, 1, z1))

			x0, x1 = xs*10, xs*11
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			z0, z1 = zs*5, zs*8
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			add(box(SlotWall, x0, 0, z0, x1, 4, z1))
		}
	}

	// Side tunnels along both long edges. Their outer wall is the perimeter
	// wall; inner wall segments leave several wide openings into the maze.
	innerSpans := [][2]float32{{-20, -14}, {-9, -4}, {0, 5}, {10, 20}}
	for _, zs := range []float32{-1, 1} {
		z0, z1 := zs*11, zs*12
		if z0 > z1 {
			z0, z1 = z1, z0
		}
		for _, span := range innerSpans {
			add(box(SlotTunnel, span[0], 0, z0, span[1], 4, z1))
		}
		rz0, rz1 := zs*11, zs*16
		if rz0 > rz1 {
			rz0, rz1 = rz1, rz0
		}
		add(box(SlotTunnel, -20, 4, rz0, 20, 5, rz1))
	}

	// Arena lighting comes from the level's invisible point lights (and optional
	// transparent or visible light tiles authored in the editor); the arena no
	// longer bakes visual-only 1x1 lamp cubes into its geometry.

	// Visual-only helper for the distant skyline silhouettes.
	lamp := func(slot Slot, x0, y0, z0, x1, y1, z1 float32) {
		p := box(slot, x0, y0, z0, x1, y1, z1)
		p.visualOnly = true
		add(p)
	}

	// Distant megastructure silhouettes beyond the perimeter walls break up the
	// skyline. They are visual-only, unreachable, and grid-aligned.
	towers := []struct {
		x0, z0, x1, z1, y1 float32
		alien              bool
	}{
		{-52, -30, -43, -22, 26, false},
		{-55, 20, -48, 27, 20, false},
		{44, -28, 52, -20, 25, true},
		{48, 18, 55, 25, 30, true},
		{-25, -35, -19, -29, 19, false},
		{20, 27, 27, 33, 23, true},
	}
	for _, t := range towers {
		lamp(SlotBorder, t.x0, -2, t.z0, t.x1, t.y1, t.z1)
		winSlot := SlotLampCool
		if t.alien {
			winSlot = SlotLampAlien
		}
		for _, y := range []float32{float32(int(t.y1) / 2), t.y1 - 4} {
			lamp(winSlot, t.x0-1, y, t.z0-1, t.x1+1, y+1, t.z1+1)
		}
		lamp(SlotBorder, t.x0, t.y1, t.z0, t.x0+1, t.y1+4, t.z0+1)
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

// AddToPack builds the procedural arena layout on top of an existing pack.
// Raw authored block/prop assets are compiled before this step; procedural
// visual fallbacks are only generated when a corresponding raw asset is
// absent. This keeps the arena layout (collision mesh, style materials, and
// level document) deterministic while the editable geometry lives in .blend
// files under assets/.
func AddToPack(p *assets.Pack) error {
	if p == nil {
		return fmt.Errorf("nil pack")
	}
	// Drop the former combined visual mesh when regenerating.
	delete(p.Meshes, assets.MeshID("arena/mesh/level/visual"))
	// Ensure style materials and procedural fallback textures exist. Existing
	// rawasset materials with the same runtime IDs are preserved.
	for _, def := range []struct {
		id   assets.TextureID
		name string
		kind string
	}{
		{TextureGrid, "arena grid", "grid"},
		{"arena/texture/tile/panel", "arena panel", "panel"},
		{"arena/texture/tile/hazard", "arena hazard stripes", "hazard"},
		{"arena/texture/tile/ribs", "arena ribs", "ribs"},
		{"arena/texture/tile/plain", "arena plain metal", "plain"},
	} {
		if _, exists := p.Textures[def.id]; exists {
			continue
		}
		// Only materialize fallback textures when a material actually needs them.
		needed := false
		for _, spec := range materialSpecs {
			tex := spec.texture
			if tex == "" {
				tex = TextureGrid
			}
			if tex != def.id {
				continue
			}
			if _, exists := p.Materials[MaterialID(spec.slot)]; !exists {
				needed = true
			}
		}
		if needed == false {
			continue
		}
		p.Textures[def.id] = assets.Texture{
			ID: def.id, Name: def.name, Width: 64, Height: 64,
			Format: assets.TextureFormatRGBA8, Data: arenaTexturePixels(64, def.kind),
		}
	}
	for _, spec := range materialSpecs {
		if _, exists := p.Materials[MaterialID(spec.slot)]; exists {
			continue
		}
		tex := spec.texture
		if tex == "" {
			tex = TextureGrid
		}
		p.Materials[MaterialID(spec.slot)] = assets.Material{
			ID: MaterialID(spec.slot), Name: "arena " + string(spec.slot),
			BaseColor: spec.color, Specular: spec.spec, Shininess: spec.shine,
			Emissive: spec.emissive,
			Layers:   []assets.MaterialLayer{{Texture: tex, UVSet: 0, Blend: assets.BlendReplace}},
		}
	}
	visualBuilders := make(map[string]*meshBuilder, len(visualAssets))
	for _, def := range visualAssets {
		if _, exists := p.Meshes[def.MeshID]; exists {
			continue
		}
		visualBuilders[def.Name] = newMeshBuilder()
	}
	collisionBuilder := newMeshBuilder()
	for _, prim := range BuildWorld() {
		addTo := func(b *meshBuilder) {
			if prim.kind == "box" {
				b.addBox(prim.slot, prim.min, prim.max)
			} else {
				b.addRamp(prim.slot, prim.min, prim.max, prim.high)
			}
		}
		name := visualAssetName(prim)
		if builder, ok := visualBuilders[name]; ok {
			addTo(builder)
		}
		if !prim.visualOnly {
			addTo(collisionBuilder)
		}
	}
	for _, def := range visualAssets {
		builder, ok := visualBuilders[def.Name]
		if !ok {
			continue
		}
		mesh, hasGeometry, err := buildSlotMesh(builder, def.slot, def.MeshID, "arena "+def.Name)
		if err != nil {
			return err
		}
		if !hasGeometry {
			return fmt.Errorf("arena visual asset %q has no geometry", def.Name)
		}
		p.Meshes[def.MeshID] = mesh
	}
	collision, err := buildCollisionMesh(collisionBuilder, CollisionMesh)
	if err != nil {
		return err
	}
	p.Meshes[CollisionMesh] = collision
	return nil
}

func arenaTexturePixels(size int, kind string) []byte {
	data := make([]byte, 0, size*size*4)
	cell := size / 4
	panel := size / 2
	grain := func(x, y int) int {
		return ((x*7+y*13+(x*y)%5)%7 - 3) * 2
	}
	clampByte := func(v int) byte {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return byte(v)
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			g := grain(x, y)
			v := 0
			switch kind {
			case "grid":
				v = 228
				if (x/cell+y/cell)%2 == 1 {
					v = 214
				}
				if x%cell == 0 || y%cell == 0 {
					v = 150
				} else if x%cell == 1 || y%cell == 1 {
					v = 250
				}
			case "hazard":
				if ((x+y)/8)%2 == 0 {
					v = 236
				} else {
					v = 176
				}
				if y%32 == 0 || y%32 == 1 {
					v = 120
				}
			case "panel":
				base := 222
				if (x/panel+y/panel)%2 == 1 {
					base = 212
				}
				v = base
				lx, ly := x%panel, y%panel
				if lx == 0 || ly == 0 {
					v = 135
				} else if lx == 1 || ly == 1 {
					v = 248
				} else if lx == panel-1 || ly == panel-1 {
					v = 188
				}
				if (lx == 5 || lx == panel-6) && (ly == 5 || ly == panel-6) {
					v = 118
				} else if (lx == 6 || lx == panel-5) && (ly == 5 || ly == panel-6) {
					v = 246
				}
			case "ribs":
				v = 218
				if y%16 == 0 {
					v = 125
				} else if y%16 == 1 {
					v = 248
				} else if y%16 == 15 {
					v = 184
				}
				if (x%32 == 6 || x%32 == 26) && y%16 == 5 {
					v = 140
				}
				if (x%32 == 7 || x%32 == 27) && y%16 == 5 {
					v = 250
				}
			default: // plain
				v = 222
			}
			v += g
			// Sparse vertical scratch variation, deterministic and seamless.
			if kind != "plain" && (x*3+y*5)%37 == 0 {
				v -= 14
			}
			b := clampByte(v)
			data = append(data, b, b, b, 255)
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
		{-37, 4, -2}, {-36, 4, -2},
		{-37, 4, 2}, {-36, 4, 2},
	}
	yorpSpawns := [][3]float32{
		{36, 4, -4}, {36, 4, 0}, {36, 4, 4},
		{18, 0, 14}, {17, 0, 14}, {18, 0, -14}, {17, 0, -14},
		{6, 0, 1}, {6, 0, -1},
	}
	// Forward tunnel markers come first so the initial Gargs contest the middle
	// early; later respawns rotate back through the nest markers.
	gargSpawns := [][3]float32{
		{18, 0, 14}, {18, 0, -14},
		{36, 4, -2}, {36, 4, 2}, {35, 4, 0},
	}
	vorticonSpawns := [][3]float32{
		{24, 0, -12}, {24, 0, 12},
		{12, 0, -8}, {12, 0, 8}, {28, 4, 0},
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
	for i, p := range vorticonSpawns {
		entities = append(entities, spawnEntity(fmt.Sprintf("vorticon_spawn_%02d", i+1), "vorticon_spawn", p))
	}
	var lights []levels.LightSpec
	addPoint := func(id string, pos [3]float32, col [3]float32, intensity, radius float32) {
		lights = append(lights, levels.LightSpec{
			ID: id, Type: levels.LightPoint,
			Transform: levels.TransformSpec{Position: vec3(pos)},
			Color:     levels.RGB{col[0], col[1], col[2]}, Intensity: intensity, Range: radius,
		})
	}
	warm := [3]float32{1.0, 0.72, 0.40}
	alienWarm := [3]float32{1.0, 0.56, 0.30}
	cyan := [3]float32{0.35, 0.78, 1.0}
	violet := [3]float32{0.78, 0.40, 1.0}
	// High-ground floodlights behind the spawn screens.
	addPoint("light_high_keen_l", [3]float32{-31, 7, -4}, warm, 2.0, 17)
	addPoint("light_high_keen_r", [3]float32{-31, 7, 4}, warm, 2.0, 17)
	addPoint("light_high_alien_l", [3]float32{31, 7, -4}, alienWarm, 2.0, 17)
	addPoint("light_high_alien_r", [3]float32{31, 7, 4}, alienWarm, 2.0, 17)
	// Ramp mouths: cyan on the Keen side, violet on the alien side.
	for _, z := range []float32{-8, 8} {
		addPoint(fmt.Sprintf("light_ramp_keen_%+.0f", z), [3]float32{-18, 3, z}, cyan, 1.6, 13)
		addPoint(fmt.Sprintf("light_ramp_alien_%+.0f", z), [3]float32{18, 3, z}, violet, 1.6, 13)
	}
	// Overlook under-lighting.
	addPoint("light_overlook_keen", [3]float32{-21, 3, 0}, cyan, 1.5, 11)
	addPoint("light_overlook_alien", [3]float32{21, 3, 0}, violet, 1.5, 11)
	// Central tunnel.
	for i, x := range []float32{-5, 0, 5} {
		addPoint(fmt.Sprintf("light_center_%d", i), [3]float32{x, 3, 0}, [3]float32{0.62, 0.35, 1.0}, 1.4, 10)
	}
	// Side tunnels.
	for _, z := range []float32{-14, 14} {
		for i, x := range []float32{-12, -4, 4, 12} {
			c := cyan
			if x > 0 {
				c = violet
			}
			addPoint(fmt.Sprintf("light_side_%+.0f_%d", z, i), [3]float32{x, 3, z}, c, 1.3, 10)
		}
	}
	// Maze cover markers.
	for i, x := range []float32{-7, 7} {
		c := cyan
		if x > 0 {
			c = violet
		}
		for j, z := range []float32{-7, 7} {
			addPoint(fmt.Sprintf("light_maze_%d_%d", i, j), [3]float32{x, 2, z}, c, 1.0, 8)
		}
	}
	return &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            LevelID,
		Style:         "arena",
		Name:          "Practice Arena",
		Metadata: levels.Metadata{
			Author: "gokeen",
			Notes:  "Symmetric team arena: high grounds at both ends, side tunnels, central tunnel, and a cover maze.",
			Tags:   []string{"arena", "team"},
		},
		Environment: levels.Environment{
			Ambient: levels.RGB{0.24, 0.25, 0.32},
			Sun: &levels.Sun{
				Direction: levels.Vec3{-0.50, -0.62, 0.35},
				Color:     levels.RGB{1.0, 0.88, 0.72},
				Intensity: 0.9,
			},
			Fog: &levels.Fog{
				Color: levels.RGB{0.12, 0.11, 0.24},
				Start: 52,
				End:   155,
			},
		},
		Rules:    &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Geometry: buildGeometry(),
		Spawn: levels.Spawn{
			Position: vec3(keenSpawns[0]),
			// Face along the spawn alcove toward its -Z exit; the spawn-screen
			// wall is on the player's right, so the first view is not a wall.
			Rotation: levels.Euler{0, 0, 0},
		},
		Entities: entities,
		Lights:   lights,
		Triggers: []levels.TriggerSpec{},
	}
}

func boolPtr(v bool) *bool { return &v }

func buildGeometry() []levels.GeometryInstance {
	out := make([]levels.GeometryInstance, 0, len(visualAssets)+1)
	for _, def := range visualAssets {
		out = append(out, levels.GeometryInstance{
			ID:        def.Name,
			Mesh:      string(def.MeshID),
			Transform: levels.TransformSpec{Position: levels.Vec3{}, Rotation: levels.Euler{}},
			Visible:   boolPtr(true),
		})
	}
	out = append(out, levels.GeometryInstance{
		ID:        "collision",
		Mesh:      string(CollisionMesh),
		Transform: levels.TransformSpec{Position: levels.Vec3{}, Rotation: levels.Euler{}},
		Visible:   boolPtr(false),
	})
	return out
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
