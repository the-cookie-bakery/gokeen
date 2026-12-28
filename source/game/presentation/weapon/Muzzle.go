package weapon

import maths "gokeen/engine/mathematics"

// GunMuzzleLocal is the barrel tip in the shared zap-pistol mesh's local
// coordinates. It is shared by the world prop and first-person viewmodel.
var GunMuzzleLocal = maths.V3(0.02, 0.08, -0.80)

// GunMuzzle returns the world-space barrel tip for a placed pistol.
func GunMuzzle(model maths.Mat4) maths.Vec3 {
	return model.TransformPoint(GunMuzzleLocal)
}
