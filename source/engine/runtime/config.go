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

// DefaultConfig returns the engine's standard 120 Hz simulation settings.
func DefaultConfig() Config {
	return Config{
		FixedStep:    1.0 / 120.0,
		MaxFrameTime: 0.1,
		MaxSteps:     12,
	}
}
