package arena

import maths "gokeen/engine/mathematics"
import "math"

func portalForward(yaw float32) maths.Vec3 {
	return maths.V3(float32(math.Sin(float64(yaw))), 0, -float32(math.Cos(float64(yaw))))
}
