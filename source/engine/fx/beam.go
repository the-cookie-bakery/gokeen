package fx

import maths "gokeen/engine/mathematics"

type beam struct {
	start, end maths.Vec3
	width      float32
	col        [4]float32
	life       float32
	maxLife    float32
}
