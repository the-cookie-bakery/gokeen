package animations

import maths "gokeen/engine/mathematics"
import "math"

func quatFromTo(a, b maths.Vec3) maths.Quat {

	if (a.LengthSquared() < 1e-10 || b.LengthSquared() < 1e-10) == false {

		a = a.Normalize()
		b = b.Normalize()
		dot := a.Dot(b)
		if dot <= 0.99999 {

			if dot < -0.99999 {

				axis := a.Cross(maths.V3(0, 1, 0))
				if axis.LengthSquared() < 1e-5 {
					axis = a.Cross(maths.V3(1, 0, 0))
				}
				return maths.QFromAxisAngle(axis.Normalize(), maths.Pi)

			}
			axis := a.Cross(b)
			angle := float32(math.Acos(float64(clampf(dot, -1, 1))))
			return maths.QFromAxisAngle(axis, angle)

		} else {
			return maths.QIdentity()
		}

	} else {
		return maths.QIdentity()
	}

}
