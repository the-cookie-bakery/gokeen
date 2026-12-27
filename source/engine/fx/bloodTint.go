package fx

func bloodTint(col [4]float32, f float32) [3]float32 {
	return [3]float32{
		minf(1, col[0]*f),
		minf(1, col[1]*f),
		minf(1, col[2]*f),
	}
}
