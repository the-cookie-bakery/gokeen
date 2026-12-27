package maths

func M4Translate(v Vec3) Mat4 {

	m := M4Identity()
	m[12], m[13], m[14] = v.X, v.Y, v.Z
	return m

}
