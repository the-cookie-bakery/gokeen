package levels

import maths "gokeen/engine/mathematics"

func tilePolygonNormal(pts []maths.Vec3) maths.Vec3 {

	for i := 1; i+1 < len(pts); i++ {

		n := pts[i].Sub(pts[0]).Cross(pts[i+1].Sub(pts[0]))
		if n.LengthSquared() > 1e-12 {
			return n
		}

	}
	return maths.Vec3{}

}
