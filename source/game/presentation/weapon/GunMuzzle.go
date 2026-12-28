package weapon

import maths "gokeen/engine/mathematics"

// GunMuzzle returns the world-space barrel tip for a placed pistol.
func GunMuzzle(model maths.Mat4) maths.Vec3 {
	return model.TransformPoint(GunMuzzleLocal)
}
