package session

import maths "gokeen/engine/mathematics"

// KeyDoorView is read-only keycard door state used by rendering and clients.
type KeyDoorView struct {
	ID       string
	Position maths.Vec3
	Yaw      float32
	Size     maths.Vec3
	Radius   float32
	Key      uint8
	Card     string
	Open     bool
}
