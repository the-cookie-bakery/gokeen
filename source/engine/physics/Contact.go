package physics

import maths "gokeen/engine/mathematics"

type Contact struct {
	Point         maths.Vec3
	Normal        maths.Vec3
	Depth         float32
	TriangleIndex int
}
