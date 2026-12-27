package menu

import gameui "gokeen/game/presentation/ui"

func levelActionRects(w, h float32) [7]gameui.Rect {

	p := levelPanelRect(w, h)
	x := p.X + p.W - 386
	y0 := p.Y + 80
	var out [7]gameui.Rect
	for i := range out {
		out[i] = gameui.Rect{X: x, Y: y0 + float32(i)*54, W: 362, H: 44}
	}
	return out

}
