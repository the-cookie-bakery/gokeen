package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"

func groundCheckWorld(world physics.Space, a *Actor, capsule physics.Capsule, p Profile) bool {

	if world == nil || a.Velocity.Y+a.Momentum.Y > 0.1 {
		return false
	} else {
		// A nearby floor isn't contact. Measure the bottom sphere's distance
		// to the supporting plane, including on slopes, before stopping gravity.
		const tolerance = .003
		hit, ok := world.Raycast(maths.NewRay(capsule.A, mathsV3(0, -1, 0)), 2*(p.Radius+tolerance))
		return ok && hit.Normal.Y > .5 && hit.Distance*hit.Normal.Y <= p.Radius+tolerance

	}

}
