package maths

// LookAtRH returns a view matrix using right-handed coordinates where the
// camera looks down -Z.
func LookAtRH(eye, target, up Vec3) Mat4 {

	forward := target.Sub(eye).Normalize()
	if forward.LengthSquared() <= Epsilon {
		forward = V3(0, 0, -1)
	}
	right := forward.Cross(up).Normalize()
	if right.LengthSquared() <= Epsilon {
		right = V3(1, 0, 0)
	}
	true_up := right.Cross(forward)
	return Mat4{
		right.X, true_up.X, -forward.X, 0,
		right.Y, true_up.Y, -forward.Y, 0,
		right.Z, true_up.Z, -forward.Z, 0,
		-right.Dot(eye), -true_up.Dot(eye), forward.Dot(eye), 1,
	}

}
