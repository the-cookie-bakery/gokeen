package maths

import "math"

func EmptyAABB() AxisAlignedBoundingBox {
	return AxisAlignedBoundingBox{
		Min: V3(float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(1))),
		Max: V3(float32(math.Inf(-1)), float32(math.Inf(-1)), float32(math.Inf(-1))),
	}
}
