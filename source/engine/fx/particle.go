package fx

import maths "gokeen/engine/mathematics"

type particle struct {
	pos, vel      maths.Vec3
	gravity, drag float32
	rot, rotVel   float32
	sizeA, sizeB  float32
	life, maxLife float32
	colA, colB    [4]float32
	cell          uint8
	additive      bool
	plasma        bool
}
