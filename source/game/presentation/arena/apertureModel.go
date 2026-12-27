package arena

import maths "gokeen/engine/mathematics"

func apertureModel(center maths.Vec3, yaw, width, height float32) maths.Mat4 {

	r := portalRight(yaw)
	n := portalForward(yaw)
	return maths.Mat4{
		r.X * width, r.Y * width, r.Z * width, 0,
		0, height, 0, 0,
		n.X, n.Y, n.Z, 0,
		center.X, center.Y, center.Z, 1,
	}

}
