package components

import maths "gokeen/engine/mathematics"

// KeyDoor is a colored keycard door component.
type KeyDoor struct {
	ID       string
	Position maths.Vec3
	Yaw      float32
	Size     maths.Vec3
	Radius   float32
	Key      uint8
	Card     string
	Open     bool
}
