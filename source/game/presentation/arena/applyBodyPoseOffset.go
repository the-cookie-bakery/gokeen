package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"

func applyBodyPoseOffset(local []maths.Transform, sk *animations.Skeleton, bone string, pitch, yaw, roll, drop float32) {

	delta := maths.QIdentity()
	if pitch != 0 || yaw != 0 || roll != 0 {
		delta = maths.QFromEuler(pitch, yaw, roll)
	}
	animations.ApplyModelSpaceOffset(local, sk, bone, delta, maths.V3(0, drop, 0))

}
