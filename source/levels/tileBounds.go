package levels

import "gokeen/assets"
import maths "gokeen/engine/mathematics"

func tileBounds(verts []assets.Vertex) maths.AxisAlignedBoundingBox {

	if len(verts) != 0 {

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

	} else {
		return maths.AxisAlignedBoundingBox{}
	}

}
