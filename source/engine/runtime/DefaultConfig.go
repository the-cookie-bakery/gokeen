package runtime

// DefaultConfig returns the engine's standard 120 Hz simulation settings.
func DefaultConfig() Config {
	return Config{
		FixedStep:    1.0 / 120.0,
		MaxFrameTime: 0.1,
		MaxSteps:     12,
	}
}
