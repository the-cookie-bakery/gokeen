package fx

import maths "gokeen/engine/mathematics"

// Light is a transient dynamic light produced by muzzle flashes, hits, and
// spawn effects. The renderer adds these to the scene light list.
type Light struct {
	Position  maths.Vec3
	Color     [3]float32
	Radius    float32
	Intensity float32
}
