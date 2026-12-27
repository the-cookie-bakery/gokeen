package ui

// TextWidthFace returns the advance width for a string using the given face.
func TextWidthFace(text string, scale float32, face FontFace) float32 {

	count := 0
	for _, r := range text {

		if r == '\n' {
			continue
		}
		count++

	}
	advance := float32(6)
	if face == FontGalactic {

		advance = 15

	}
	if count != 0 {
		return float32(count)*advance*scale - scale
	} else {
		return 0
	}

}
