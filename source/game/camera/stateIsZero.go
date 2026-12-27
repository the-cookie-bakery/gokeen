package camera

import enginecamera "gokeen/engine/camera"
import maths "gokeen/engine/mathematics"

// stateIsZero reports whether state has no usable target pose.
func stateIsZero(state enginecamera.State) bool {
	return state.Eye == (maths.Vec3{}) && state.Target == (maths.Vec3{})
}
