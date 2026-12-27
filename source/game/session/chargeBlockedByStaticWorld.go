package session

import "gokeen/engine/physics"

// chargeBlockedByStaticWorld distinguishes a wall stop from floor/ramp contact
// by probing slightly ahead of the capsule along the charge direction.
func chargeBlockedByStaticWorld(world physics.Space, a *Actor, p Profile, dt float32) bool {

	if world != nil {

		probe := profileCapsule(p, a.Position.Add(a.ChargeDir.Scale(GargChargeSpeed*dt*1.5)))
		contacts := world.CapsuleContacts(probe)
		for _, c := range contacts {
			if c.Normal.Y < 0.6 && c.Normal.Dot(a.ChargeDir) < -0.3 {
				return true
			}
		}
		return false

	} else {
		return false
	}

}
