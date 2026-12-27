package session

import maths "gokeen/engine/mathematics"
import "math"

// TransformPortalDirection maps a direction in source-portal space into the
// destination exit-gateway frame. The source and exit right/forward axes
// invert while up stays up, which maps a straight entry (-sourceNormal) to a
// straight exit (+exitForward) and preserves diagonal angles.
func TransformPortalDirection(v maths.Vec3, src_yaw, dst_yaw float32) maths.Vec3 {

	sr := maths.V3(float32(math.Cos(float64(src_yaw))), 0, float32(math.Sin(float64(src_yaw))))
	sf := maths.V3(float32(math.Sin(float64(src_yaw))), 0, -float32(math.Cos(float64(src_yaw))))
	dr := maths.V3(float32(math.Cos(float64(dst_yaw))), 0, float32(math.Sin(float64(dst_yaw))))
	df := maths.V3(float32(math.Sin(float64(dst_yaw))), 0, -float32(math.Cos(float64(dst_yaw))))
	x := v.Dot(sr)
	z := v.Dot(sf)
	return dr.Scale(-x).Add(maths.V3(0, v.Y, 0)).Add(df.Scale(-z))

}
