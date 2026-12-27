package menu

import gameui "gokeen/game/presentation/ui"

func hostButtonRects(w, h float32) (gameui.Rect, gameui.Rect) {

	cx := w * 0.5
	y := h*0.5 + 200
	return gameui.Rect{X: cx - 320, Y: y, W: 320, H: 52}, gameui.Rect{X: cx + 40, Y: y, W: 280, H: 52}

}
