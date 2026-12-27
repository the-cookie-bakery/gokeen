package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"

func groundCheckWorld(world physics.Space, a *Actor, capsule physics.Capsule, p Profile) bool {

	if (world == nil || a.Velocity.Y > 0.1) == false {

		origin := capsule.A.Add(mathsV3(0, 0.05, 0))
		hit, ok := world.Raycast(maths.NewRay(origin, mathsV3(0, -1, 0)), p.Radius+0.3)
		return ok && hit.Normal.Y > 0.5

	} else {
		return false
	}

}
