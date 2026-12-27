package ui

// TextWidth returns the advance width of text at the given pixel scale.
func TextWidth(text string, scale float32) float32 {

	count := 0
	for _, r := range text {

		if r == '\n' {
			continue
		}
		count++

	}
	if count != 0 {
		return float32(count)*6*scale - scale
	} else {
		return 0
	}

}
