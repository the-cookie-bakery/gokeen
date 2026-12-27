package blenderasset

type CaptureMesh struct {
	Object   string          `json:"object"`
	Material string          `json:"material"`
	Vertices []CaptureVertex `json:"vertices"`
	Indices  []uint32        `json:"indices"`
}
