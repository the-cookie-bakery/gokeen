package fx

import maths "gokeen/engine/mathematics"
import "math"

func surfaceAxes(normal, spray maths.Vec3) (n, u, v maths.Vec3) {

	n = normal
	if n.LengthSquared() < 1e-6 {
		n = maths.V3(0, 1, 0)
	}
	n = n.Normalize()
	u = spray.Sub(n.Scale(spray.Dot(n)))
	if u.LengthSquared() < 1e-5 {

		up := maths.V3(0, 1, 0)
		if math.Abs(float64(n.Y)) > 0.85 {
			up = maths.V3(1, 0, 0)
		}
		u = up.Cross(n)

	}
	if u.LengthSquared() < 1e-6 {
		u = maths.V3(1, 0, 0)
	}
	u = u.Normalize()
	v = u.Cross(n)
	if v.LengthSquared() < 1e-6 {
		v = maths.V3(0, 0, 1)
	}
	v = v.Normalize()
	return n, u, v

}
