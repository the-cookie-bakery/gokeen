package components

import maths "gokeen/engine/mathematics"

// Checkpoint marks a respawn/state-save trigger volume entity.
type Checkpoint struct {
	ID        string
	Position  maths.Vec3
	Volume    maths.Vec3
	Radius    float32
	SaveState bool
}
