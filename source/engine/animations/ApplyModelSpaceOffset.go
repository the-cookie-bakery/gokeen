package animations

import maths "gokeen/engine/mathematics"

// ApplyModelSpaceOffset layers a model-space rotation delta and translation
// onto one bone of a local pose. Use this for body leaning, flinches, and
// crouches: bone-local axes may differ from model axes because a Blender
// armature's root bone has its own bind orientation.
func ApplyModelSpaceOffset(local []maths.Transform, skeleton *Skeleton, bone string, delta maths.Quat, offset maths.Vec3) {

	if len(local) == 0 || skeleton == nil {
		return
	}
	idx := BoneIndex(skeleton, bone)
	if idx < 0 || idx >= len(local) {
		return
	}
	_, world_rot, err := buildWorldFromLocal(skeleton, local)
	if err != nil {
		return
	}
	parent_rot := maths.QIdentity()
	if p := skeleton.Bones[idx].Parent; p >= 0 {
		parent_rot = world_rot[p]
	}
	if delta.LengthSquared() > maths.Epsilon {

		want_rot := delta.Mul(world_rot[idx]).Normalize()
		local[idx].Rotation = parent_rot.Conjugate().Mul(want_rot).Normalize()

	}
	if offset.LengthSquared() > maths.Epsilon {
		local[idx].Position = local[idx].Position.Add(parent_rot.Conjugate().Rotate(offset))
	}

}
