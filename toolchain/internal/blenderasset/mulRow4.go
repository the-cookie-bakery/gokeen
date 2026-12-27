package blenderasset

func mulRow4(a, b [16]float64) [16]float64 {

	var r [16]float64
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {

			var sum float64
			for k := 0; k < 4; k++ {
				sum += a[row*4+k] * b[k*4+col]
			}
			r[row*4+col] = sum

		}
	}
	return r

}
