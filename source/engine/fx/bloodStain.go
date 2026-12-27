package fx

import maths "gokeen/engine/mathematics"

type bloodStain struct {
	pos, normal      maths.Vec3
	axisU, axisV     maths.Vec3
	width, height    float32
	anchorU, anchorV float32
	startW, startH   float32
	cell             uint8
	color            [3]float32
	alpha            float32
	wetness          float32
	age, life        float32
	growTime         float32
}
