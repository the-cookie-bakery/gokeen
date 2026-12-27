package session

import maths "gokeen/engine/mathematics"

func insideVolume(pos, center, size maths.Vec3, radius float32) bool {

	if radius > 0 {
		return pos.Sub(center).Length() <= radius
	} else if size.X <= 0 && size.Y <= 0 && size.Z <= 0 {
		return false
	} else {

		a := pos.X - center.X
		b := pos.Y - center.Y
		c := pos.Z - center.Z
		return a >= -size.X*0.5 && a <= size.X*0.5 &&
			b >= -size.Y*0.5 && b <= size.Y*0.5 &&
			c >= -size.Z*0.5 && c <= size.Z*0.5

	}

}
