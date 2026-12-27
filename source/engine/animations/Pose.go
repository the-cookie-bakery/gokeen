package animations

import maths "gokeen/engine/mathematics"

type Pose struct {
	Local []maths.Transform
	World []maths.Mat4
	Skin  []maths.Mat4
}

func NewPose(bone_count int) Pose {
	return Pose{
		Local: make([]maths.Transform, bone_count),
		World: make([]maths.Mat4, bone_count),
		Skin:  make([]maths.Mat4, bone_count),
	}
}
