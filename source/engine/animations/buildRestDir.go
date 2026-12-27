package animations

import maths "gokeen/engine/mathematics"

func buildRestDir(r *LocomotionRig, bone, parent int) maths.Vec3 {

	pos, _, _ := buildWorldFromLocal(r.skeleton, r.restLocal)
	return pos[bone].Sub(pos[parent]).Normalize()

}
