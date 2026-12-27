package vulkan

type pushConstants struct {
	Model      mathsMat4
	BaseColor  [4]float32
	Parameters [4]float32
	Emissive   [4]float32
	// Effects: x = zap amount, y = zap phase, z = dissolve amount, w = seed.
	Effects [4]float32
}
