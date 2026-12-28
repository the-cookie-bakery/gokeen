package menu

import gameui "gokeen/game/presentation/ui"

func mainButtonRects(w, h float32) [7]gameui.Rect {

	bw, bh, gap := float32(344), float32(42), float32(6)
	x := w*0.5 - bw*0.5
	y0 := h*0.5 - 126
	var out [7]gameui.Rect
	for i := range out {
		out[i] = gameui.Rect{X: x, Y: y0 + float32(i)*(bh+gap), W: bw, H: bh}
	}
	return out

}
