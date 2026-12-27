package editor

func editorPropPanelRect(w, h float32, n int) Rect {

	ph := float32(86 + n*34 + 68)
	if ph > h-30 {
		ph = h - 30
	}
	return Rect{X: w*0.5 - 390, Y: h*0.5 - ph*0.5, W: 780, H: ph}

}
