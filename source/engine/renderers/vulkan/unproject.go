package vulkan

func unproject(inv mathsMat4, x, y, z float32) mathsVec3 {
	return inv.TransformPoint(mathsV3(x, y, z))
}
