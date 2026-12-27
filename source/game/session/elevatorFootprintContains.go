package session

import maths "gokeen/engine/mathematics"
import "math"

func elevatorFootprintContains(pos, center, size maths.Vec3, margin float32) bool {
	return math.Abs(float64(pos.X-center.X)) <= float64(size.X*0.5+margin) &&
		math.Abs(float64(pos.Z-center.Z)) <= float64(size.Z*0.5+margin)
}
