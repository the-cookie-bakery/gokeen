package physics

import maths "gokeen/engine/mathematics"
import "math"

// raycastSphere intersects a ray with a sphere.
func raycastSphere(ray maths.Ray, center maths.Vec3, radius, max_dist float32) (Hit, bool) {

	if radius > 0 {

		direction := ray.Direction
		if direction.LengthSquared() >= 1e-8 {

			oc := ray.Origin.Sub(center)
			b := oc.Dot(direction)
			c := oc.Dot(oc) - radius*radius
			discriminant := b*b - c
			if discriminant >= 0 {

				root := float32(math.Sqrt(float64(discriminant)))
				distance := -b - root
				if distance < 0 {

					distance = -b + root
				}

				if (distance < 0 || distance > max_dist) == false {

					point := ray.At(distance)
					normal := point.Sub(center)
					if normal.LengthSquared() > 1e-8 {

						normal = normal.Normalize()
					}

					return Hit{Distance: distance, Point: point, Normal: normal}, true

				} else {
					return Hit{}, false
				}

			} else {
				return Hit{}, false
			}

		} else {
			return Hit{}, false
		}

	} else {
		return Hit{}, false
	}

}
