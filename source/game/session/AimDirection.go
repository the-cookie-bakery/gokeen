package session

import maths "gokeen/engine/mathematics"
import "math"

// AimDirection converts yaw/pitch to a unit forward vector.
func AimDirection(yaw, pitch float32) maths.Vec3 {

	cp := float32(math.Cos(float64(pitch)))
	sp := float32(math.Sin(float64(pitch)))
	sy := float32(math.Sin(float64(yaw)))
	cy := float32(math.Cos(float64(yaw)))
	v := maths.V3(sy*cp, sp, -cy*cp)
	if v.LengthSquared() >= 1e-12 {
		return v.Normalize()
	} else {
		return maths.V3(0, 0, -1)
	}

}
