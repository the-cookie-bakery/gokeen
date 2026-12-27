package menu

import gameui "gokeen/game/presentation/ui"

func hostFieldRects(w, h float32) [8]gameui.Rect {

	cx := w * 0.5
	y0 := h*0.5 - 210
	var out [8]gameui.Rect
	for i := range out {

		row := i / 2
		col := i % 2
		x := cx - 300 + float32(col)*320
		y := y0 + float32(row)*76
		out[i] = gameui.Rect{X: x, Y: y, W: 280, H: 46}

	}
	return out

}
