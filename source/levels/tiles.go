package levels

import (
	"fmt"
	"sort"

	"gokeen/assets"
	"gokeen/engine/mathematics"
)

// TileLight configures a light-source tile. Transparent lights emit a point
// light without rendering geometry; visible lights also render an emissive
// 1x1x1 lamp block using the arena lamp material for their type.
type TileLightConfig struct {
	Type      string  `json:"type"`
	Visible   bool    `json:"visible"`
	Color     RGB     `json:"color"`
	Intensity float32 `json:"intensity"`
	Range     float32 `json:"range"`
}

// TileSpec is one grid-aligned tile. Position is the minimum grid corner of a
// 1x1x1 cell; rotatable ramp tiles use Rotation.Y in 90 degree steps. Light
// tiles can share a cell with a solid tile.
type TileSpec struct {
	ID       string           `json:"id"`
	Kind     string           `json:"kind"`
	Position Vec3             `json:"position"`
	Rotation Euler            `json:"rotation"`
	Light    *TileLightConfig `json:"light,omitempty"`
}

const (
	TileFloor    = "floor"
	TileWall     = "wall"
	TileRamp     = "ramp"
	TileCover    = "cover"
	TileTunnel   = "tunnel"
	TileHigh     = "high"
	TileHazard   = "hazard"
	TilePlatform = "platform"
	TilePole     = "pole"
	TileLight    = "light"
)

const (
	LightWarm  = "warm"
	LightCool  = "cool"
	LightAlien = "alien"
)

var tileKindOrder = []string{TileFloor, TileWall, TileRamp, TileCover, TileTunnel, TileHigh, TileHazard, TilePlatform, TilePole, TileLight}

func TileKinds() []string {
	return append([]string(nil), tileKindOrder...)
}

func ValidTileKind(kind string) bool {
	for _, k := range tileKindOrder {
		if k == kind {
			return true
		}
	}
	return false
}

func ValidLightType(lightType string) bool {
	switch lightType {
	case LightWarm, LightCool, LightAlien:
		return true
	default:
		return false
	}
}

func DefaultTileLight(lightType string, visible bool) TileLightConfig {
	switch lightType {
	case LightCool:
		return TileLightConfig{Type: LightCool, Visible: visible, Color: RGB{0.36, 0.86, 1.0}, Intensity: 1.4, Range: 10}
	case LightAlien:
		return TileLightConfig{Type: LightAlien, Visible: visible, Color: RGB{0.72, 0.40, 1.0}, Intensity: 1.4, Range: 10}
	default:
		return TileLightConfig{Type: LightWarm, Visible: visible, Color: RGB{1.0, 0.82, 0.52}, Intensity: 1.5, Range: 10}
	}
}

type TileLightSource struct {
	ID       string
	Position maths.Vec3
	Light    TileLightConfig
}

// TileLightSources returns world-space point-light sources for every light tile
// in the level. The light sits at the centre of its grid cell.
func TileLightSources(level *Level) []TileLightSource {
	if level == nil {
		return nil
	}
	half := GridSize * 0.5
	var out []TileLightSource
	for _, tile := range level.Tiles {
		if tile.Kind != TileLight || tile.Light == nil {
			continue
		}
		out = append(out, TileLightSource{
			ID:       tile.ID,
			Position: tile.Position.Vector().Add(maths.V3(half, half, half)),
			Light:    *tile.Light,
		})
	}
	return out
}

const (
	TileVisualMeshID    assets.MeshID = "__level_tiles_visual"
	TileCollisionMeshID assets.MeshID = "__level_tiles_collision"
	tileUVTile                        = float32(1.0)
)

// TileVolume is a world-space cell volume derived from a gameplay tile kind.
type TileVolume struct {
	ID  string
	Min maths.Vec3
	Max maths.Vec3
}

// HazardTileVolumes returns the grid cells of lethal/hazard tiles. These tiles
// are visual-only in the static collision mesh and kill/respawn actors that
// overlap them.
func HazardTileVolumes(level *Level) []TileVolume {
	if level == nil {
		return nil
	}
	var out []TileVolume
	for _, tile := range level.Tiles {
		if tile.Kind != TileHazard {
			continue
		}
		min := tile.Position.Vector()
		out = append(out, TileVolume{ID: tile.ID, Min: min, Max: min.Add(maths.V3(GridSize, GridSize, GridSize))})
	}
	return out
}

// PoleTileVolumes returns the grid cells occupied by climbable poles.
func PoleTileVolumes(level *Level) []TileVolume {
	if level == nil {
		return nil
	}
	var out []TileVolume
	for _, tile := range level.Tiles {
		if tile.Kind != TilePole {
			continue
		}
		min := tile.Position.Vector()
		out = append(out, TileVolume{ID: tile.ID, Min: min, Max: min.Add(maths.V3(GridSize, GridSize, GridSize))})
	}
	return out
}

type tileGeo struct {
	verts   []assets.Vertex
	indices []uint32
}

func (g *tileGeo) addConvexFace(material assets.MaterialID, pts []maths.Vec3, solidCenter maths.Vec3) {
	if len(pts) < 3 {
		return
	}
	normal := tilePolygonNormal(pts)
	if normal.LengthSquared() < 1e-12 {
		return
	}
	faceCenter := maths.Vec3{}
	for _, p := range pts {
		faceCenter = faceCenter.Add(p)
	}
	faceCenter = faceCenter.Scale(1 / float32(len(pts)))
	if normal.Dot(faceCenter.Sub(solidCenter)) < 0 {
		for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
			pts[i], pts[j] = pts[j], pts[i]
		}
		normal = normal.Neg()
	}
	normal = normal.Normalize()
	base := uint32(len(g.verts))
	for _, p := range pts {
		g.verts = append(g.verts, assets.Vertex{
			Position: p,
			Normal:   normal,
			UV0:      maths.V2(tileFaceU(p, normal), tileFaceV(p, normal)),
			UV1:      maths.V2(tileFaceU(p, normal), tileFaceV(p, normal)),
			Color:    [4]uint8{255, 255, 255, 255},
		})
	}
	for i := 1; i+1 < len(pts); i++ {
		g.indices = append(g.indices, base, base+uint32(i), base+uint32(i+1))
	}
}

func tilePolygonNormal(pts []maths.Vec3) maths.Vec3 {
	for i := 1; i+1 < len(pts); i++ {
		n := pts[i].Sub(pts[0]).Cross(pts[i+1].Sub(pts[0]))
		if n.LengthSquared() > 1e-12 {
			return n
		}
	}
	return maths.Vec3{}
}

func tileFaceU(p, normal maths.Vec3) float32 {
	ax, ay, az := absTile(normal.X), absTile(normal.Y), absTile(normal.Z)
	if ay >= ax && ay >= az {
		return p.X / tileUVTile
	}
	if ax >= az {
		return p.Z / tileUVTile
	}
	return p.X / tileUVTile
}

func tileFaceV(p, normal maths.Vec3) float32 {
	ax, ay, az := absTile(normal.X), absTile(normal.Y), absTile(normal.Z)
	if ay >= ax && ay >= az {
		return p.Z / tileUVTile
	}
	return -p.Y / tileUVTile
}

func absTile(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func addTileBox(g *tileGeo, material assets.MaterialID, min, max maths.Vec3) {
	if min.X >= max.X || min.Y >= max.Y || min.Z >= max.Z {
		return
	}
	center := min.Add(max).Scale(0.5)
	x0, y0, z0 := min.X, min.Y, min.Z
	x1, y1, z1 := max.X, max.Y, max.Z
	p := func(x, y, z float32) maths.Vec3 { return maths.V3(x, y, z) }
	faces := [][]maths.Vec3{
		{p(x0, y0, z0), p(x0, y0, z1), p(x0, y1, z1), p(x0, y1, z0)},
		{p(x1, y0, z0), p(x1, y1, z0), p(x1, y1, z1), p(x1, y0, z1)},
		{p(x0, y1, z0), p(x0, y1, z1), p(x1, y1, z1), p(x1, y1, z0)},
		{p(x0, y0, z0), p(x1, y0, z0), p(x1, y0, z1), p(x0, y0, z1)},
		{p(x0, y0, z0), p(x0, y1, z0), p(x1, y1, z0), p(x1, y0, z0)},
		{p(x0, y0, z1), p(x1, y0, z1), p(x1, y1, z1), p(x0, y1, z1)},
	}
	for _, f := range faces {
		g.addConvexFace(material, f, center)
	}
}

type tileHighSide int

const (
	tileHighNegZ tileHighSide = iota + 1
	tileHighPosX
	tileHighPosZ
	tileHighNegX
)

func addTileRamp(g *tileGeo, material assets.MaterialID, min, max maths.Vec3, high tileHighSide) {
	if min.X >= max.X || min.Y >= max.Y || min.Z >= max.Z {
		return
	}
	x0, y0, z0 := min.X, min.Y, min.Z
	x1, y1, z1 := max.X, max.Y, max.Z
	p := func(x, y, z float32) maths.Vec3 { return maths.V3(x, y, z) }
	var faces [][]maths.Vec3
	switch high {
	case tileHighNegZ:
		a0, a1 := p(x0, y0, z1), p(x1, y0, z1)
		b0, b1 := p(x0, y1, z0), p(x1, y1, z0)
		c0, c1 := p(x0, y0, z0), p(x1, y0, z0)
		faces = [][]maths.Vec3{{a0, a1, b1, b0}, {b0, b1, c1, c0}, {a0, a1, c1, c0}, {a0, b0, c0}, {a1, b1, c1}}
	case tileHighPosX:
		a0, a1 := p(x0, y0, z0), p(x0, y0, z1)
		b0, b1 := p(x1, y1, z0), p(x1, y1, z1)
		c0, c1 := p(x1, y0, z0), p(x1, y0, z1)
		faces = [][]maths.Vec3{{a0, a1, b1, b0}, {b0, b1, c1, c0}, {a0, a1, c1, c0}, {a0, b0, c0}, {a1, b1, c1}}
	case tileHighPosZ:
		a0, a1 := p(x0, y0, z0), p(x1, y0, z0)
		b0, b1 := p(x0, y1, z1), p(x1, y1, z1)
		c0, c1 := p(x0, y0, z1), p(x1, y0, z1)
		faces = [][]maths.Vec3{{a0, a1, b1, b0}, {b0, b1, c1, c0}, {a0, a1, c1, c0}, {a0, b0, c0}, {a1, b1, c1}}
	case tileHighNegX:
		a0, a1 := p(x1, y0, z0), p(x1, y0, z1)
		b0, b1 := p(x0, y1, z0), p(x0, y1, z1)
		c0, c1 := p(x0, y0, z0), p(x0, y0, z1)
		faces = [][]maths.Vec3{{a0, a1, b1, b0}, {b0, b1, c1, c0}, {a0, a1, c1, c0}, {a0, b0, c0}, {a1, b1, c1}}
	}
	center := maths.Vec3{}
	count := 0
	for _, f := range faces {
		for _, pt := range f {
			center = center.Add(pt)
			count++
		}
	}
	if count > 0 {
		center = center.Scale(1 / float32(count))
	}
	for _, f := range faces {
		g.addConvexFace(material, append([]maths.Vec3(nil), f...), center)
	}
}

func tileRampHigh(rotationY float32) tileHighSide {
	yaw := rotationY
	for yaw < 0 {
		yaw += 360
	}
	switch int(mathRound(yaw/90)) % 4 {
	case 1:
		return tileHighPosX
	case 2:
		return tileHighPosZ
	case 3:
		return tileHighNegX
	default:
		return tileHighNegZ
	}
}

func mathRound(v float32) float32 {
	if v >= 0 {
		return float32(int(v + 0.5))
	}
	return float32(int(v - 0.5))
}

// BuildTileMeshes compiles the level's grid tiles into world-space visual and
// collision meshes without needing a pre-baked pack asset. Transparent light
// tiles generate no geometry; visible light tiles generate visual-only emissive
// cubes and never contribute collision.
func BuildTileMeshes(level *Level, pack *assets.Pack) (visual assets.Mesh, collision assets.Mesh, hasTiles bool, err error) {
	if level == nil || len(level.Tiles) == 0 {
		return assets.Mesh{}, assets.Mesh{}, false, nil
	}
	if pack == nil {
		return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("tile meshes require an asset pack")
	}
	visByMat := make(map[assets.MaterialID]*tileGeo)
	colGeo := &tileGeo{}
	for _, tile := range level.Tiles {
		min := tile.Position.Vector()
		max := min.Add(maths.V3(GridSize, GridSize, GridSize))
		if tile.Kind == TileLight {
			if tile.Light == nil || !tile.Light.Visible {
				continue
			}
			mat, ok := pack.LightMaterial(level.Style, tile.Light.Type, true)
			if !ok {
				return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("style %q has no visible material for %s light tiles", level.Style, tile.Light.Type)
			}
			g := visByMat[mat]
			if g == nil {
				g = &tileGeo{}
				visByMat[mat] = g
			}
			addTileBox(g, mat, min, max)
			continue
		}
		mat, ok := pack.TileMaterial(level.Style, tile.Kind)
		if !ok {
			return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("style %q has no material for %q tiles", level.Style, tile.Kind)
		}
		g := visByMat[mat]
		if g == nil {
			g = &tileGeo{}
			visByMat[mat] = g
		}
		switch tile.Kind {
		case TileRamp:
			high := tileRampHigh(tile.Rotation[1])
			addTileRamp(g, mat, min, max, high)
			addTileRamp(colGeo, mat, min, max, high)
		case TileHazard:
			// Hazards are visible volumes but are handled as lethal tile triggers
			// by the session runtime rather than static collision.
			addTileBox(g, mat, min, max)
		case TilePlatform:
			// Thin platform: solid slab occupying the top quarter of the cell.
			slabMin := maths.V3(min.X, max.Y-GridSize*0.25, min.Z)
			addTileBox(g, mat, slabMin, max)
			addTileBox(colGeo, mat, slabMin, max)
		case TilePole:
			// Climbable poles render as a narrow vertical shaft and never block
			// movement.
			inset := GridSize * 0.375
			poleMin := maths.V3(min.X+inset, min.Y, min.Z+inset)
			poleMax := maths.V3(max.X-inset, max.Y, max.Z-inset)
			addTileBox(g, mat, poleMin, poleMax)
		default:
			addTileBox(g, mat, min, max)
			addTileBox(colGeo, mat, min, max)
		}
	}
	mats := make([]assets.MaterialID, 0, len(visByMat))
	for mat := range visByMat {
		mats = append(mats, mat)
	}
	sort.Slice(mats, func(i, j int) bool { return mats[i] < mats[j] })
	visual = assets.Mesh{ID: TileVisualMeshID, Name: "level tiles visual"}
	for _, mat := range mats {
		g := visByMat[mat]
		if g == nil || len(g.indices) == 0 {
			continue
		}
		base := uint32(len(visual.Vertices))
		visual.Vertices = append(visual.Vertices, g.verts...)
		start := uint32(len(visual.Indices))
		for _, idx := range g.indices {
			visual.Indices = append(visual.Indices, idx+base)
		}
		visual.Submeshes = append(visual.Submeshes, assets.Submesh{
			Material: mat, IndexStart: start, IndexCount: uint32(len(g.indices)),
		})
	}
	if len(visual.Vertices) == 0 || len(visual.Indices) == 0 {
		return assets.Mesh{}, assets.Mesh{}, false, nil
	}
	visual.Bounds = tileBounds(visual.Vertices)
	collision = assets.Mesh{ID: TileCollisionMeshID, Name: "level tiles collision"}
	collision.Vertices = append(collision.Vertices, colGeo.verts...)
	collision.Indices = append(collision.Indices, colGeo.indices...)
	if len(collision.Vertices) > 0 {
		collision.Bounds = tileBounds(collision.Vertices)
	}
	return visual, collision, true, nil
}

func tileBounds(verts []assets.Vertex) maths.AABB {
	if len(verts) == 0 {
		return maths.AABB{}
	}
	min := verts[0].Position
	max := min
	for _, v := range verts[1:] {
		p := v.Position
		if p.X < min.X {
			min.X = p.X
		}
		if p.Y < min.Y {
			min.Y = p.Y
		}
		if p.Z < min.Z {
			min.Z = p.Z
		}
		if p.X > max.X {
			max.X = p.X
		}
		if p.Y > max.Y {
			max.Y = p.Y
		}
		if p.Z > max.Z {
			max.Z = p.Z
		}
	}
	return maths.NewAABB(min, max)
}

// SortedTileKinds returns the tile kinds in the deterministic order used by
// editors and mesh builders.
func SortedTileKinds() []string {
	out := append([]string(nil), tileKindOrder...)
	sort.SliceStable(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
