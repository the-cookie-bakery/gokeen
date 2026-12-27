package camera

import maths "gokeen/engine/mathematics"

// DefaultState returns a valid forward-looking camera state.
func DefaultState() State {
	return State{
		Eye:        maths.V3(0, 0, 0),
		Target:     maths.V3(0, 0, -1),
		Up:         maths.V3(0, 1, 0),
		Projection: DefaultPerspective(),
	}
}
