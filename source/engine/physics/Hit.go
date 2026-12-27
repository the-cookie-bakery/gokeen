package physics

import maths "gokeen/engine/mathematics"

type Hit struct {
	Distance      float32
	Point         maths.Vec3
	Normal        maths.Vec3
	TriangleIndex int
}
