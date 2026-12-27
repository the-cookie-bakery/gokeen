package maths

import "math"

func QFromAxisAngle(axis Vec3, angle float32) Quat {

	axis = axis.Normalize()
	if axis.LengthSquared() > Epsilon {

		s := float32(math.Sin(float64(angle) / 2))
		return Quat{
			W: float32(math.Cos(float64(angle) / 2)),
			X: axis.X * s,
			Y: axis.Y * s,
			Z: axis.Z * s,
		}

	} else {
		return QIdentity()
	}

}
