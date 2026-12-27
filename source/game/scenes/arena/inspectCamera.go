package arena

import maths "gokeen/engine/mathematics"

// InspectCamera is a fixed screenshot camera loaded from the environment for
// the asset showcase capture helper.
type InspectCamera struct {
	Eye    maths.Vec3
	Target maths.Vec3
	FOV    float32
}
