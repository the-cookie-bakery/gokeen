package arena

import maths "gokeen/engine/mathematics"
import "math"

// QuatFromForward builds a rotation whose local -Z axis points along dir.
func QuatFromForward(dir maths.Vec3) maths.Quat {

	dir = dir.Normalize()
	from := maths.V3(0, 0, -1)
	dot := from.Dot(dir)
	if dot >= -0.9999 {

		axis := from.Cross(dir).Normalize()
		angle := float32(math.Acos(float64(dot)))
		return maths.QFromAxisAngle(axis, angle)

	} else {
		return maths.QFromAxisAngle(maths.V3(0, 1, 0), maths.Pi)
	}

}
