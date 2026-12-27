package physics

import maths "gokeen/engine/mathematics"

func component(v maths.Vec3, axis int) float32 {
	switch axis {

	case 1:
		return v.Y

	case 2:
		return v.Z

	default:
		return v.X

	}
}
