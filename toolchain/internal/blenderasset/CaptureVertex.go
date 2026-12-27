package blenderasset

type CaptureVertex struct {
	Position [3]float32      `json:"position"`
	Normal   [3]float32      `json:"normal"`
	UV0      [2]float32      `json:"uv0"`
	UV1      [2]float32      `json:"uv1"`
	Color    [4]uint8        `json:"color"`
	Groups   []CaptureWeight `json:"groups"`
}
