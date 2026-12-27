package physics

import maths "gokeen/engine/mathematics"

// Body is a collider (solid or trigger) placed in a physics World. Position
// is the feet/center reference depending on shape: capsules use feet position,
// spheres and boxes use center position.
type Body struct {
	ID              BodyID
	Owner           uint64
	Motion          Motion
	Shape           ShapeKind
	Position        maths.Vec3
	Velocity        maths.Vec3
	SupportVelocity maths.Vec3
	Radius          float32
	Height          float32
	Mass            float32
	HalfExtents     maths.Vec3
	Layer           uint32
	Mask            uint32
	Enabled         bool
}

// Capsule converts a capsule body into a world-space Capsule.
func (b *Body) Capsule() Capsule {

	radius := b.Radius
	if radius <= 0 {

		radius = 0.5
	}

	height := b.Height
	if height < radius*2 {

		height = radius * 2
	}

	bottom := b.Position.Add(maths.V3(0, radius, 0))
	top := b.Position.Add(maths.V3(0, height-radius, 0))
	return Capsule{A: bottom, B: top, Radius: radius}

}

// Bounds returns the world-space bounding box of the body.
func (b *Body) Bounds() maths.AxisAlignedBoundingBox {
	switch b.Shape {

	case ShapeBox:
		half := b.HalfExtents
		return maths.NewAABB(b.Position.Sub(half), b.Position.Add(half))

	case ShapeSphere:
		radius := b.Radius
		if radius <= 0 {

			radius = 0.5
		}

		r := maths.V3(radius, radius, radius)
		return maths.NewAABB(b.Position.Sub(r), b.Position.Add(r))

	default:
		return b.Capsule().Bounds()

	}
}
