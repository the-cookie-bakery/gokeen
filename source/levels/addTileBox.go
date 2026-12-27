package levels

import "gokeen/assets"
import maths "gokeen/engine/mathematics"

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
