package animations

import maths "gokeen/engine/mathematics"

type Bone struct {
	Name        string
	Parent      int32
	Local       maths.Transform
	InverseBind maths.Mat4
}
