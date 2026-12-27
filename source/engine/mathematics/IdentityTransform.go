package maths

func IdentityTransform() Transform {
	return Transform{
		Position: Vec3{},
		Rotation: QIdentity(),
		Scale:    V3(1, 1, 1),
	}
}
