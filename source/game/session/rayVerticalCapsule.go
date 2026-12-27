package session

import maths "gokeen/engine/mathematics"
import "math"

func rayVerticalCapsule(origin, dir, a, b maths.Vec3, radius float32, max_dist float32) (float32, bool) {

	best := float32(math.Inf(1))
	// Infinite vertical cylinder clipped to the capsule's segment span.
	aa := dir.X*dir.X + dir.Z*dir.Z
	if aa > 1e-8 {

		ox, oz := origin.X-a.X, origin.Z-a.Z
		bb := 2 * (ox*dir.X + oz*dir.Z)
		cc := ox*ox + oz*oz - radius*radius
		disc := bb*bb - 4*aa*cc
		if disc >= 0 {

			sq := float32(math.Sqrt(float64(disc)))
			for _, t := range []float32{(-bb - sq) / (2 * aa), (-bb + sq) / (2 * aa)} {

				if t < 0 || t > best || t > max_dist {
					continue
				}
				y := origin.Y + dir.Y*t
				if y >= a.Y && y <= b.Y {
					best = t
				}

			}

		}

	}
	for _, center := range []maths.Vec3{a, b} {
		if t, ok := raySphere(origin, dir, center, radius); ok && t < best && t <= max_dist {
			best = t
		}
	}
	if math.IsInf(float64(best), 1) == false {
		return best, true
	} else {
		return 0, false
	}

}
