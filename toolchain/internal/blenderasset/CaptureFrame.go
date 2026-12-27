package blenderasset

type CaptureFrame struct {
	Frame    float64     `json:"frame"`
	Matrices [][]float64 `json:"matrices"` // [bone][16], Blender armature-space row-major
}
