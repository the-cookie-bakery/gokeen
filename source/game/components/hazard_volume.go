package components

import maths "gokeen/engine/mathematics"

// HazardVolume is a lethal tile volume component.
type HazardVolume struct {
	ID  string
	Min maths.Vec3
	Max maths.Vec3
}
