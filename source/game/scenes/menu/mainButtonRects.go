package menu

import gameui "gokeen/game/presentation/ui"

func mainButtonRects(w, h float32) [6]gameui.Rect {

	bw, bh, gap := float32(340), float32(46), float32(9)
	x := w*0.5 - bw*0.5
	y0 := h*0.5 - 158
	var out [6]gameui.Rect
	for i := range out {
		out[i] = gameui.Rect{X: x, Y: y0 + float32(i)*(bh+gap), W: bw, H: bh}
	}
	return out

}
