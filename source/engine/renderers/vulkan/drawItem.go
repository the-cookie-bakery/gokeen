package vulkan

type drawItem struct {
	mesh       *gpuMesh
	material   *gpuMaterial
	model      mathsMat4
	indexStart uint32
	indexCount uint32
	flash      float32
}
