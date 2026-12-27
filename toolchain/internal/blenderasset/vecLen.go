package blenderasset

import maths "gokeen/engine/mathematics"
import "math"

func vecLen(v maths.Vec3) float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z)))
}
