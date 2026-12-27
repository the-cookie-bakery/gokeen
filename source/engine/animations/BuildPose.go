package animations

import maths "gokeen/engine/mathematics"

func BuildPose(skeleton *Skeleton, local []maths.Transform) Pose {

	pose := NewPose(len(skeleton.Bones))
	for i, bone := range skeleton.Bones {

		tr := maths.IdentityTransform()
		if i < len(local) {
			tr = local[i]
		}
		pose.Local[i] = tr
		m := tr.Matrix()
		if bone.Parent >= 0 && int(bone.Parent) < i {
			m = pose.World[bone.Parent].Mul(m)
		}
		pose.World[i] = m
		pose.Skin[i] = m.Mul(bone.InverseBind)

	}
	return pose

}
