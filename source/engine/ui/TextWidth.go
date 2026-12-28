package ui

// TextWidth returns the advance width of text at the given pixel scale.
func TextWidth(text string, scale float32) float32 {

	return TextWidthFace(text, scale, FontDefault)

}
