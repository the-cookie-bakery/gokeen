package vulkan

type portalPush struct {
	ViewProjection mathsMat4
	Model          mathsMat4
	Tint           [4]float32
	Viewport       [4]float32
	ClipPlane      [4]float32
}
