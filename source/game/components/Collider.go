package components

import "gokeen/engine/physics"

// Collider links an entity to a physics body and its gameplay layer metadata.
type Collider struct {
	Body    physics.BodyID
	Radius  float32
	Height  float32
	Layer   uint32
	Mask    uint32
	Trigger bool
}
