package components

import maths "gokeen/engine/mathematics"

// Velocity stores linear world velocity and an optional angular yaw rate.
type Velocity struct {
	Linear  maths.Vec3
	Angular float32
}
