package fx

import maths "gokeen/engine/mathematics"

type bloodDrop struct {
	pos, vel     maths.Vec3
	radius       float32
	color        [3]float32
	age, life    float32
	gravityScale float32
}
