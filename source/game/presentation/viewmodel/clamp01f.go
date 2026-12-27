package viewmodel

func clamp01f(value float32) float32 {
	return clamp(value, 0, 1)
}
