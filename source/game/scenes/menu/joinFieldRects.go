package menu

import gameui "gokeen/game/presentation/ui"

func joinFieldRects(w, h float32) (gameui.Rect, gameui.Rect) {

	cx := w * 0.5
	y := h*0.5 - 180
	return gameui.Rect{X: cx - 350, Y: y, W: 250, H: 50}, gameui.Rect{X: cx - 60, Y: y, W: 410, H: 50}

}
