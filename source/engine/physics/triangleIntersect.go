package physics

import maths "gokeen/engine/mathematics"
import "math"

func triangleIntersect(ray maths.Ray, tri Triangle, max_dist float32) (t float32, ok bool) {

	const eps = 1e-6
	e1 := tri.B.Sub(tri.A)
	e2 := tri.C.Sub(tri.A)
	pvec := ray.Direction.Cross(e2)
	det := e1.Dot(pvec)
	if math.Abs(float64(det)) >= eps {

		inv_det := 1 / det
		tvec := ray.Origin.Sub(tri.A)
		u := tvec.Dot(pvec) * inv_det
		if (u < 0 || u > 1) == false {

			qvec := tvec.Cross(e1)
			v := ray.Direction.Dot(qvec) * inv_det
			if (v < 0 || u+v > 1) == false {

				distance := e2.Dot(qvec) * inv_det
				if (distance < 0 || distance > max_dist) == false {
					return distance, true
				} else {
					return 0, false
				}

			} else {
				return 0, false
			}

		} else {
			return 0, false
		}

	} else {
		return 0, false
	}

}
