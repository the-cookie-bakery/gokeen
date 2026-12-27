package hud

func PauseButtonRect(w, h float32, index int) Rect {

	bw, bh := float32(300), float32(54)
	x := w*0.5 - bw*0.5
	y := h*0.5 - 16 + float32(index)*66
	return Rect{X: x, Y: y, W: bw, H: bh}

}
