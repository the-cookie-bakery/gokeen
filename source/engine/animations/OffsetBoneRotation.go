package animations

import maths "gokeen/engine/mathematics"

// OffsetBoneRotation layers a local-space rotation delta onto a bone.
func OffsetBoneRotation(local []maths.Transform, bone int, delta maths.Quat, weight float32) {

	if bone < 0 || bone >= len(local) || weight <= 0 {
		return
	}
	if weight > 1 {
		weight = 1
	}
	q := maths.QIdentity().Slerp(delta, weight)
	local[bone].Rotation = local[bone].Rotation.Mul(q).Normalize()

}
