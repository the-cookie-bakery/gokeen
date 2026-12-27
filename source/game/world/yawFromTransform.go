package world

import maths "gokeen/engine/mathematics"
import "math"

// yawFromTransform extracts horizontal yaw from a transform's rotation.
func yawFromTransform(transform maths.Transform) float32 {

	forward := transform.Rotation.Rotate(maths.V3(0, 0, -1))
	if (forward.X == 0 && forward.Z == 0) == false {
		return float32(math.Atan2(float64(forward.X), float64(-forward.Z)))
	} else {
		return 0
	}

}
