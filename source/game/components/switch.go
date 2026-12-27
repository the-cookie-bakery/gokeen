package components

import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"

// Switch is a triggerable switch linked to a key door or elevator entity.
type Switch struct {
	ID            string
	Position      maths.Vec3
	Volume        maths.Vec3
	Radius        float32
	Cooldown      float32
	CooldownTimer float32
	Once          bool
	Activated     bool
	LinkDoor      ecs.EntityID
	LinkElevator  ecs.EntityID
	Inside        map[uint32]bool
}
