package runtime

import "time"

// Config controls fixed-step simulation and frame pacing.
type Config struct {
	FixedStep    float32
	MaxFrameTime float32
	MaxSteps     int
	FrameLimit   time.Duration
	Frames       int
}
