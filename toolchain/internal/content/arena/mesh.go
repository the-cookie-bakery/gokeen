package arena

import (
	"gokeen/assets"
	"gokeen/engine/mathematics"
)

const uvTile = float32(2.0)

type quadFace struct {
	slot Slot
	pts  []maths.Vec3
}

type slotGeometry struct {
	verts   []assets.Vertex
	indices []uint32
}

type meshBuilder struct {
	slots map[Slot]*slotGeometry
}

func newMeshBuilder() *meshBuilder {
	return &meshBuilder{slots: make(map[Slot]*slotGeometry)}
}

func (b *meshBuilder) slot(name Slot) *slotGeometry {
	g, ok := b.slots[name]
	if !ok {
		g = &slotGeometry{}
		b.slots[name] = g
	}
	return g
}

// addConvexFace adds a planar polygon whose vertices are ordered around its
// perimeter. The face is oriented so its right-handed normal points away from
// solidCenter, matching the engine's CCW front-face convention.
func (b *meshBuilder) addConvexFace(slot Slot, pts []maths.Vec3, solidCenter maths.Vec3) {
	if len(pts) < 3 {
		return
	}
	normal := polygonNormal(pts)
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
	g := b.slot(slot)
	base := uint32(len(g.verts))
	for _, p := range pts {
		g.verts = append(g.verts, assets.Vertex{
			Position: p,
			Normal:   normal,
			UV0:      faceUV(p, normal),
			UV1:      faceUV(p, normal),
			Color:    [4]uint8{255, 255, 255, 255},
		})
	}
	for i := 1; i+1 < len(pts); i++ {
		g.indices = append(g.indices, base, base+uint32(i), base+uint32(i+1))
	}
}

func polygonNormal(pts []maths.Vec3) maths.Vec3 {
	for i := 1; i+1 < len(pts); i++ {
		n := pts[i].Sub(pts[0]).Cross(pts[i+1].Sub(pts[0]))
		if n.LengthSquared() > 1e-12 {
			return n
		}
	}
	return maths.Vec3{}
}

func faceUV(p, normal maths.Vec3) maths.Vec2 {
	ax, ay, az := abs32(normal.X), abs32(normal.Y), abs32(normal.Z)
	if ay >= ax && ay >= az {
		return maths.V2(p.X/uvTile, p.Z/uvTile)
	}
	if ax >= az {
		return maths.V2(p.Z/uvTile, -p.Y/uvTile)
	}
	return maths.V2(p.X/uvTile, -p.Y/uvTile)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func (b *meshBuilder) addBox(slot Slot, min, max maths.Vec3) {
	if min.X >= max.X || min.Y >= max.Y || min.Z >= max.Z {
		return
	}
	center := min.Add(max).Scale(0.5)
	x0, y0, z0 := min.X, min.Y, min.Z
	x1, y1, z1 := max.X, max.Y, max.Z
	p := func(x, y, z float32) maths.Vec3 { return maths.V3(x, y, z) }
	faces := [][]maths.Vec3{
		{p(x0, y0, z0), p(x0, y0, z1), p(x0, y1, z1), p(x0, y1, z0)}, // -X
		{p(x1, y0, z0), p(x1, y1, z0), p(x1, y1, z1), p(x1, y0, z1)}, // +X
		{p(x0, y1, z0), p(x0, y1, z1), p(x1, y1, z1), p(x1, y1, z0)}, // +Y
		{p(x0, y0, z0), p(x1, y0, z0), p(x1, y0, z1), p(x0, y0, z1)}, // -Y
		{p(x0, y0, z0), p(x0, y1, z0), p(x1, y1, z0), p(x1, y0, z0)}, // -Z
		{p(x0, y0, z1), p(x1, y0, z1), p(x1, y1, z1), p(x0, y1, z1)}, // +Z
	}
	for _, f := range faces {
		b.addConvexFace(slot, f, center)
	}
}

// addRamp builds a triangular prism whose top slopes from Max.Y on the high
// side down to Min.Y on the low side.
func (b *meshBuilder) addRamp(slot Slot, min, max maths.Vec3, high HighSide) {
	if min.X >= max.X || min.Y >= max.Y || min.Z >= max.Z {
		return
	}
	x0, y0, z0 := min.X, min.Y, min.Z
	x1, y1, z1 := max.X, max.Y, max.Z
	p := func(x, y, z float32) maths.Vec3 { return maths.V3(x, y, z) }
	var faces [][]maths.Vec3
	switch high {
	case HighNegX:
		// Cross-section in XY, extruded along Z. Low side is +X.
		a0, a1 := p(x1, y0, z0), p(x1, y0, z1) // low edge
		b0, b1 := p(x0, y1, z0), p(x0, y1, z1) // high top edge
		c0, c1 := p(x0, y0, z0), p(x0, y0, z1) // high bottom edge
		faces = [][]maths.Vec3{
			{a0, a1, b1, b0}, // slope
			{b0, b1, c1, c0}, // high vertical face
			{a0, a1, c1, c0}, // bottom
			{a0, b0, c0},     // -Z side
			{a1, b1, c1},     // +Z side
		}
	case HighPosX:
		// Low side is -X.
		a0, a1 := p(x0, y0, z0), p(x0, y0, z1)
		b0, b1 := p(x1, y1, z0), p(x1, y1, z1)
		c0, c1 := p(x1, y0, z0), p(x1, y0, z1)
		faces = [][]maths.Vec3{
			{a0, a1, b1, b0}, {b0, b1, c1, c0}, {a0, a1, c1, c0},
			{a0, b0, c0}, {a1, b1, c1},
		}
	case HighNegZ:
		// Cross-section in ZY, extruded along X. Low side is +Z.
		a0, a1 := p(x0, y0, z1), p(x1, y0, z1)
		b0, b1 := p(x0, y1, z0), p(x1, y1, z0)
		c0, c1 := p(x0, y0, z0), p(x1, y0, z0)
		faces = [][]maths.Vec3{
			{a0, a1, b1, b0}, {b0, b1, c1, c0}, {a0, a1, c1, c0},
			{a0, b0, c0}, {a1, b1, c1},
		}
	case HighPosZ:
		// Low side is -Z.
		a0, a1 := p(x0, y0, z0), p(x1, y0, z0)
		b0, b1 := p(x0, y1, z1), p(x1, y1, z1)
		c0, c1 := p(x0, y0, z1), p(x1, y0, z1)
		faces = [][]maths.Vec3{
			{a0, a1, b1, b0}, {b0, b1, c1, c0}, {a0, a1, c1, c0},
			{a0, b0, c0}, {a1, b1, c1},
		}
	default:
		return
	}
	center := maths.Vec3{}
	for _, f := range faces {
		for _, pt := range f {
			center = center.Add(pt)
		}
	}
	faceCount := 0
	for _, f := range faces {
		faceCount += len(f)
	}
	center = center.Scale(1 / float32(faceCount))
	for _, f := range faces {
		b.addConvexFace(slot, append([]maths.Vec3(nil), f...), center)
	}
}

// buildSlotMesh extracts one slot's geometry into a standalone indexed mesh.
func buildSlotMesh(builder *meshBuilder, slot Slot, id assets.MeshID, name string) (assets.Mesh, bool, error) {
	if builder == nil {
		return assets.Mesh{}, false, nil
	}
	g, ok := builder.slots[slot]
	if !ok || len(g.indices) == 0 {
		return assets.Mesh{}, false, nil
	}
	mesh := assets.Mesh{ID: id, Name: name}
	mesh.Vertices = append(mesh.Vertices, g.verts...)
	mesh.Indices = append(mesh.Indices, g.indices...)
	mesh.Submeshes = []assets.Submesh{{
		Material:   MaterialID(slot),
		IndexStart: 0,
		IndexCount: uint32(len(mesh.Indices)),
	}}
	mesh.Bounds = meshBounds(mesh.Vertices)
	return mesh, true, nil
}

// buildCollisionMesh concatenates all collidable slots into one runtime mesh.
func buildCollisionMesh(builder *meshBuilder, id assets.MeshID) (assets.Mesh, error) {
	collision := assets.Mesh{ID: id, Name: "arena collision"}
	if builder == nil {
		return collision, nil
	}
	for _, slot := range MaterialOrder() {
		g, ok := builder.slots[slot]
		if !ok || len(g.indices) == 0 {
			continue
		}
		base := uint32(len(collision.Vertices))
		collision.Vertices = append(collision.Vertices, g.verts...)
		start := uint32(len(collision.Indices))
		for _, idx := range g.indices {
			collision.Indices = append(collision.Indices, idx+base)
		}
		collision.Submeshes = append(collision.Submeshes, assets.Submesh{
			Material:   MaterialID(slot),
			IndexStart: start,
			IndexCount: uint32(len(g.indices)),
		})
	}
	collision.Bounds = meshBounds(collision.Vertices)
	return collision, nil
}

func meshBounds(verts []assets.Vertex) maths.AABB {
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
