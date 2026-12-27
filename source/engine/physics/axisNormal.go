package physics

import maths "gokeen/engine/mathematics"

// axisNormal returns a unit axis normal with the supplied sign.
func axisNormal(axis int, sign float32) maths.Vec3 {
	switch axis {

	case 0:
		return maths.V3(sign, 0, 0)

	case 1:
		return maths.V3(0, sign, 0)

	default:
		return maths.V3(0, 0, sign)

	}
}
