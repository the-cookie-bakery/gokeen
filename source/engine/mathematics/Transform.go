package maths

type Transform struct {
	Position Vec3
	Rotation Quat
	Scale    Vec3
}

func (t Transform) Matrix() Mat4 {

	if t.Rotation.LengthSquared() <= Epsilon {
		t.Rotation = QIdentity()
	}
	return M4Translate(t.Position).Mul(t.Rotation.Mat4()).Mul(M4Scale(t.Scale))

}

func (t Transform) TransformPoint(v Vec3) Vec3 {
	return t.Matrix().TransformPoint(v)
}

func (t Transform) TransformVector(v Vec3) Vec3 {
	return t.Rotation.Rotate(v.Mul(t.Scale))
}

func (t Transform) Inverse() Transform {

	inv_scale := V3(1, 1, 1)
	if t.Scale.X != 0 {
		inv_scale.X = 1 / t.Scale.X
	}
	if t.Scale.Y != 0 {
		inv_scale.Y = 1 / t.Scale.Y
	}
	if t.Scale.Z != 0 {
		inv_scale.Z = 1 / t.Scale.Z
	}
	inv_rot := t.Rotation.Conjugate().Normalize()
	inv_pos := inv_rot.Rotate(t.Position.Neg().Mul(inv_scale))
	return Transform{Position: inv_pos, Rotation: inv_rot, Scale: inv_scale}

}

func (t Transform) IsFinite() bool {
	return t.Position.IsFinite() && t.Rotation.IsFinite() && t.Scale.IsFinite()
}

func (t Transform) Lerp(o Transform, alpha float32) Transform {
	return Transform{
		Position: t.Position.Lerp(o.Position, alpha),
		Rotation: t.Rotation.Slerp(o.Rotation, alpha),
		Scale:    t.Scale.Lerp(o.Scale, alpha),
	}
}
