package physics

import maths "gokeen/engine/mathematics"

type Capsule struct {
	A      maths.Vec3
	B      maths.Vec3
	Radius float32
}

func NewCapsule(bottom, top maths.Vec3, radius float32) Capsule {
	return Capsule{A: bottom, B: top, Radius: radius}
}

func (c Capsule) Bounds() maths.AxisAlignedBoundingBox {

	r := maths.V3(c.Radius, c.Radius, c.Radius)
	return maths.NewAABB(c.A.Min(c.B).Sub(r), c.A.Max(c.B).Add(r))

}

func (c Capsule) Translated(v maths.Vec3) Capsule {
	return Capsule{A: c.A.Add(v), B: c.B.Add(v), Radius: c.Radius}
}

func (c Capsule) Height() float32 {
	return c.A.Distance(c.B)
}

func (c Capsule) Center() maths.Vec3 {
	return c.A.Add(c.B).Scale(0.5)
}

func (c Capsule) Bottom() maths.Vec3 {
	return c.A
}

func (c Capsule) Top() maths.Vec3 {
	return c.B
}
