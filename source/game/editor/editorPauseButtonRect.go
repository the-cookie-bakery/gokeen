package editor

func editorPauseButtonRect(w, h float32, index int) Rect {

	bw, bh := float32(320), float32(50)
	x := w*0.5 - bw*0.5
	y := h*0.5 - 42 + float32(index)*62
	return Rect{X: x, Y: y, W: bw, H: bh}

}
