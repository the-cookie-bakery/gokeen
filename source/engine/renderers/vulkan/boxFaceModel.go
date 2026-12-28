//go:build linux

package vulkan

func boxFaceModel(center, axis_u, axis_v mathsVec3) mathsMat4 {
	return mathsMat4{
		axis_u.X, axis_u.Y, axis_u.Z, 0,
		axis_v.X, axis_v.Y, axis_v.Z, 0,
		0, 0, 0, 0,
		center.X, center.Y, center.Z, 1,
	}
}
