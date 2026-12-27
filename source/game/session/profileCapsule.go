package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"

func profileCapsule(p Profile, pos maths.Vec3) physics.Capsule {
	return physics.NewCapsule(
		pos.Add(mathsV3(0, p.Radius, 0)),
		pos.Add(mathsV3(0, p.Height-p.Radius, 0)),
		p.Radius,
	)
}
