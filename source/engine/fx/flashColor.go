package fx

func flashColor(c [4]float32, a float32) [4]float32 {
	return [4]float32{minf(1, c[0]+0.35), minf(1, c[1]+0.3), minf(1, c[2]+0.25), a}
}
