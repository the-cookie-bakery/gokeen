package fx

import maths "gokeen/engine/mathematics"

type decal struct {
	pos, normal maths.Vec3
	size        float32
	stretch     float32 // elongation along the decal tangent axis
	rot         float32
	cell        uint8
	col         [4]float32
	life        float32
	maxLife     float32
}
