package physics

import maths "gokeen/engine/mathematics"

type Triangle struct {
	A, B, C maths.Vec3
}

func (t Triangle) Bounds() maths.AxisAlignedBoundingBox {
	return maths.AABBFromPoints(t.A, t.B, t.C)
}

func (t Triangle) Normal() maths.Vec3 {
	return t.B.Sub(t.A).Cross(t.C.Sub(t.A)).Normalize()
}

func (t Triangle) Centroid() maths.Vec3 {
	return t.A.Add(t.B).Add(t.C).Scale(1.0 / 3.0)
}
