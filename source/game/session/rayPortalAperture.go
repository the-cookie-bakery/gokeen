package session

import maths "gokeen/engine/mathematics"
import "gokeen/game/components"
import "math"

// rayPortalAperture intersects a ray with a portal doorway's opening plane.
func rayPortalAperture(origin, dir maths.Vec3, d *components.Door) (float32, bool) {

	if (d == nil || d.Volume.X <= 0 || d.Volume.Y <= 0) == false {

		forward := maths.V3(float32(math.Sin(float64(d.Yaw))), 0, -float32(math.Cos(float64(d.Yaw))))
		denom := dir.Dot(forward)
		origin_along := origin.Sub(d.Position).Dot(forward)
		if origin_along > 0 && denom < -1e-5 {

			t := d.Position.Sub(origin).Dot(forward) / denom
			if t > 0.02 {

				point := origin.Add(dir.Scale(t))
				right := maths.V3(float32(math.Cos(float64(d.Yaw))), 0, float32(math.Sin(float64(d.Yaw))))
				rel := point.Sub(d.Position)
				if math.Abs(float64(rel.Dot(right))) > float64(d.Volume.X*0.5) {
					return 0, false
				} else if math.Abs(float64(rel.Y)) > float64(d.Volume.Y*0.5) {
					return 0, false
				} else {
					return t, true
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
