package session

import maths "gokeen/engine/mathematics"

func actorOverlapsTileVolume(a *Actor, min, max maths.Vec3) bool {

	prof := a.Profile()
	if a.Position.X+prof.Radius <= min.X || a.Position.X-prof.Radius >= max.X {
		return false
	} else if a.Position.Z+prof.Radius <= min.Z || a.Position.Z-prof.Radius >= max.Z {
		return false
	} else if a.Position.Y+prof.Height <= min.Y || a.Position.Y >= max.Y {
		return false
	} else {
		return true
	}

}
