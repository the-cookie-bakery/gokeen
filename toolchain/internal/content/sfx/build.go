package sfx

func build(seconds float32, layers func(dst []float32), peak float32) []float32 {

	dst := newBuffer(seconds)
	layers(dst)
	normalize(dst, peak)
	fadeEdges(dst, 0.003)
	return dst

}
