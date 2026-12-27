package physics

import maths "gokeen/engine/mathematics"
import "math"

// raycastAABB intersects a ray with an axis-aligned box.
func raycastAABB(ray maths.Ray, box maths.AxisAlignedBoundingBox, max_dist float32) (Hit, bool) {

	direction := ray.Direction
	t_min := float32(0)
	t_max := max_dist
	normal := maths.Vec3{}
	axes := [3][2]float32{
		{ray.Origin.X, direction.X},
		{ray.Origin.Y, direction.Y},
		{ray.Origin.Z, direction.Z},
	}
	mins := [3]float32{box.Min.X, box.Min.Y, box.Min.Z}
	maxs := [3]float32{box.Max.X, box.Max.Y, box.Max.Z}
	for axis := 0; axis < 3; axis++ {

		origin := axes[axis][0]
		dir := axes[axis][1]
		if float32(math.Abs(float64(dir))) < 1e-8 {

			if (origin < mins[axis] || origin > maxs[axis]) == false {
				continue
			} else {
				return Hit{}, false
			}

		}

		inv := 1 / dir
		t1 := (mins[axis] - origin) * inv
		t2 := (maxs[axis] - origin) * inv
		sign := float32(-1)
		if t1 > t2 {

			t1, t2 = t2, t1
			sign = 1

		}

		if t1 > t_min {

			t_min = t1
			normal = axisNormal(axis, sign)

		}

		if t2 < t_max {

			t_max = t2
		}

		if t_min > t_max {

			return Hit{}, false
		}

	}

	if (t_min < 0 || t_min > max_dist) == false {
		return Hit{Distance: t_min, Point: ray.At(t_min), Normal: normal}, true
	} else {
		return Hit{}, false
	}

}
