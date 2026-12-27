package maths

func AABBFromPoints(points ...Vec3) AxisAlignedBoundingBox {

	b := EmptyAABB()
	for _, p := range points {
		b = b.ExpandByPoint(p)
	}
	return b

}
