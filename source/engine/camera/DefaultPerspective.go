package camera

import maths "gokeen/engine/mathematics"

// DefaultPerspective returns a sane perspective projection.
func DefaultPerspective() Projection {
	return Projection{
		Kind:        ProjectionPerspective,
		FieldOfView: 75 * maths.DegToRad,
		Near:        0.05,
		Far:         250,
	}
}
