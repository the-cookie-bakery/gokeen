package arena

import maths "gokeen/engine/mathematics"

func basisModel(center maths.Vec3, yaw float32, size maths.Vec3) maths.Mat4 {

	r := portalRight(yaw)
	n := portalForward(yaw)
	return maths.Mat4{
		r.X * size.X, r.Y * size.X, r.Z * size.X, 0,
		0, size.Y, 0, 0,
		n.X * size.Z, n.Y * size.Z, n.Z * size.Z, 0,
		center.X, center.Y, center.Z, 1,
	}

}
