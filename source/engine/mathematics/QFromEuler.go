package maths

// QFromEuler applies rotations around X, then Y, then Z.
func QFromEuler(pitch, yaw, roll float32) Quat {

	qx := QFromAxisAngle(V3(1, 0, 0), pitch)
	qy := QFromAxisAngle(V3(0, 1, 0), yaw)
	qz := QFromAxisAngle(V3(0, 0, 1), roll)
	return qz.Mul(qy).Mul(qx)

}
