package blenderasset

type CaptureBone struct {
	Name   string    `json:"name"`
	Parent string    `json:"parent"`
	Deform bool      `json:"deform"`
	Matrix []float64 `json:"matrix"` // Blender armature-space, row-major
}
