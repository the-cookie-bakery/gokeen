package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"

type meshBuilder struct {
	slots map[Slot]*slotGeometry
}

func newMeshBuilder() *meshBuilder {
	return &meshBuilder{slots: make(map[Slot]*slotGeometry)}
}

func (b *meshBuilder) slot(name Slot) *slotGeometry {

	g, ok := b.slots[name]
	if ok == false {

		g = &slotGeometry{}
		b.slots[name] = g

	}
	return g

}

// addConvexFace adds a planar polygon whose vertices are ordered around its
// perimeter. The face is oriented so its right-handed normal points away from
// solidCenter, matching the engine's CCW front-face convention.
func (b *meshBuilder) addConvexFace(slot Slot, pts []maths.Vec3, solid_center maths.Vec3) {

	if len(pts) < 3 {
		return
	}
	normal := polygonNormal(pts)
	if normal.LengthSquared() < 1e-12 {
		return
	}
	face_center := maths.Vec3{}
	for _, p := range pts {
		face_center = face_center.Add(p)
	}
	face_center = face_center.Scale(1 / float32(len(pts)))
	if normal.Dot(face_center.Sub(solid_center)) < 0 {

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
	face_count := 0
	for _, f := range faces {
		face_count += len(f)
	}
	center = center.Scale(1 / float32(face_count))
	for _, f := range faces {
		b.addConvexFace(slot, append([]maths.Vec3(nil), f...), center)
	}

}
