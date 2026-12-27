package session

import maths "gokeen/engine/mathematics"
import "math"

// YawFromDirection returns yaw for a horizontal direction.
func YawFromDirection(d maths.Vec3) float32 {
	return float32(math.Atan2(float64(d.X), float64(-d.Z)))
}
