package animations

// StalkSpec bends a multi-bone eye stem toward the look target. Children inherit
// their parent's bend, so the weights are incremental per-bone shares of the
// total curve (for a bowed stalk put the largest share on the middle bone).
type StalkSpec struct {
	Bones        []string
	YawWeights   []float32
	PitchWeights []float32
	MaxYaw       float32
	MaxPitchUp   float32
	MaxPitchDown float32
	IdleYaw      float32
	IdlePitch    float32
	IdleSpeed    float32
}
