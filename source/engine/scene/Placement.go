package scene

import maths "gokeen/engine/mathematics"

// Placement is one authored object instance in a world definition.
type Placement struct {
	ID         string
	Prefab     string
	Transform  maths.Transform
	Properties any
}
