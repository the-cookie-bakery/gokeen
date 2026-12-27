package editor

func editorPropFieldRects(w, h float32, n int) []Rect {

	panel := editorPropPanelRect(w, h, n)
	rects := make([]Rect, n)
	for i := range rects {

		y := panel.Y + 78 + float32(i)*34
		rects[i] = Rect{X: panel.X + 300, Y: y, W: panel.W - 330, H: 28}

	}
	return rects

}
