package sfx

func fadeEdges(dst []float32, seconds float32) {

	n := int(seconds * SampleRate)
	if n < 1 {
		return
	}
	if n*2 > len(dst) {
		n = len(dst) / 2
	}
	for i := 0; i < n; i++ {

		g := float32(i) / float32(n)
		dst[i] *= g
		dst[len(dst)-1-i] *= g

	}

}
