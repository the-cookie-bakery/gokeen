package vulkan

type gpuLight struct {
	PosRadius      [4]float32 // xyz position, w radius
	ColorIntensity [4]float32 // rgb color * intensity
	DirType        [4]float32 // xyz spot direction, w 0=point 1=spot
	Cone           [4]float32 // x cos(inner), y cos(outer)
}
