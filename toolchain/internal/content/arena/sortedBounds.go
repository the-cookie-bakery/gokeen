package arena

import maths "gokeen/engine/mathematics"

func sortedBounds(x0, y0, z0, x1, y1, z1 float32) (maths.Vec3, maths.Vec3) {

	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	if z0 > z1 {
		z0, z1 = z1, z0
	}
	return maths.V3(x0, y0, z0), maths.V3(x1, y1, z1)

}
