package components

import maths "gokeen/engine/mathematics"

// PoleVolume is a climbable pole tile volume component.
type PoleVolume struct {
	ID  string
	Min maths.Vec3
	Max maths.Vec3
}
