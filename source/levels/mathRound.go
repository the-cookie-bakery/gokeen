package levels

func mathRound(v float32) float32 {

	if v < 0 {
		return float32(int(v - 0.5))
	} else {
		return float32(int(v + 0.5))
	}

}
