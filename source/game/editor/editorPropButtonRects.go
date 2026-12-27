package editor

func editorPropButtonRects(w, h float32, n int) (apply, cancel Rect) {

	panel := editorPropPanelRect(w, h, n)
	y := panel.Y + panel.H - 58
	return Rect{X: w*0.5 - 230, Y: y, W: 210, H: 40},
		Rect{X: w*0.5 + 20, Y: y, W: 210, H: 40}

}
