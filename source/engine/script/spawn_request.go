package script

import maths "gokeen/engine/mathematics"

// SpawnRequest asks the host scene/builder to instantiate a predefined prefab.
type SpawnRequest struct {
	ID            string
	Prefab        string
	Transform     maths.Transform
	Properties    any
	RawProperties []byte
}
