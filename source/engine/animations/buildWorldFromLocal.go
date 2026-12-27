package animations

import maths "gokeen/engine/mathematics"
import "fmt"

// buildWorldFromLocal mirrors BuildPose's hierarchy accumulation while also
// returning per-bone world rotations needed by IK and secondary motion.
func buildWorldFromLocal(skeleton *Skeleton, local []maths.Transform) ([]maths.Vec3, []maths.Quat, error) {

	n := len(skeleton.Bones)
	pos := make([]maths.Vec3, n)
	rot := make([]maths.Quat, n)
	for i, bone := range skeleton.Bones {

		tr := maths.IdentityTransform()
		if i < len(local) {
			tr = local[i]
		}
		if bone.Parent < 0 {

			pos[i] = tr.Position
			rot[i] = tr.Rotation.Normalize()

		} else {

			p := int(bone.Parent)
			if (p >= i || p < 0) == false {

				pos[i] = pos[p].Add(rot[p].Rotate(tr.Position))
				rot[i] = rot[p].Mul(tr.Rotation).Normalize()

			} else {
				return nil, nil, fmt.Errorf("animations.BuildWorldFromLocal: Bone %q has invalid parent %d", bone.Name, bone.Parent)
			}

		}

	}
	return pos, rot, nil

}
