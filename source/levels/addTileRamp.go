package levels

import "gokeen/assets"
import maths "gokeen/engine/mathematics"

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
