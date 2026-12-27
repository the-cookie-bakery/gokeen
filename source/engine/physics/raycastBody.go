package physics

import maths "gokeen/engine/mathematics"

// raycastBody intersects a ray with one solid body approximation.
func raycastBody(ray maths.Ray, body *Body, max_dist float32) (Hit, bool) {
	switch body.Shape {

	case ShapeSphere:
		return raycastSphere(ray, body.Position, body.Radius, max_dist)

	case ShapeBox:
		return raycastAABB(ray, body.Bounds(), max_dist)

	default:
		capsule := body.Capsule()
		best := Hit{Distance: max_dist}
		found := false
		for i := 0; i < 5; i++ {

			t := float32(i) / 4
			center := capsule.A.Lerp(capsule.B, t)
			if hit, ok := raycastSphere(ray, center, capsule.Radius, best.Distance); ok == true {

				best = hit
				found = true

			}

		}

		return best, found

	}
}
