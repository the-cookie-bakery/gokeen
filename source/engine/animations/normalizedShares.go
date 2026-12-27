package animations

func normalizedShares(weights []float32, count int) []float32 {

	out := make([]float32, count)
	if len(weights) > 0 {

		var sum float32
		for i := 0; i < count; i++ {
			if i < len(weights) && weights[i] > 0 {

				out[i] = weights[i]
				sum += weights[i]

			}
		}
		if sum > 1e-6 {

			for i := range out {
				out[i] /= sum
			}
			return out

		}

	}
	for i := range out {
		out[i] = 1 / float32(count)
	}
	return out

}
