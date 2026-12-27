package editor

func editorSidebarRect(w, h float32) Rect {

	width := float32(334)
	if width > w*0.34 {
		width = w * 0.34
	}
	if width < 250 {
		width = 250
	}
	return Rect{X: w - width - 18, Y: 16, W: width, H: h - 32}

}
