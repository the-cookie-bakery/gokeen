package render

import maths "gokeen/engine/mathematics"

// Sun holds directional sunlight parameters.
type Sun struct {
	Direction maths.Vec3
	Color     [3]float32
	Intensity float32
}
