package maths

func QFromEulerDegrees(pitch, yaw, roll float32) Quat {
	return QFromEuler(pitch*DegToRad, yaw*DegToRad, roll*DegToRad)
}
