package vulkan

type fxPushConstants struct {
	ViewProjection mathsMat4
	DepthParams    [4]float32 // x=near, y=far, z=time, w=unused
	ClipPlane      [4]float32
}
