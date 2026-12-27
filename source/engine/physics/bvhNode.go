package physics

import maths "gokeen/engine/mathematics"

type bvhNode struct {
	bounds maths.AxisAlignedBoundingBox
	left   int
	right  int
	start  int
	count  int
}
