package blenderasset

type CaptureClip struct {
	Action string         `json:"action"`
	FPS    float64        `json:"fps"`
	Start  float64        `json:"start"`
	End    float64        `json:"end"`
	Frames []CaptureFrame `json:"frames"`
}
