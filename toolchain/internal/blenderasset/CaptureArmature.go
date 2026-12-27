package blenderasset

type CaptureArmature struct {
	Object string        `json:"object"`
	Bones  []CaptureBone `json:"bones"`
}
