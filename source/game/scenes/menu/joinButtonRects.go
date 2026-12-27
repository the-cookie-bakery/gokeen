package menu

import gameui "gokeen/game/presentation/ui"

func joinButtonRects(w, h float32) (gameui.Rect, gameui.Rect, gameui.Rect) {

	cx := w * 0.5
	y := h*0.5 - 94
	return gameui.Rect{X: cx - 350, Y: y, W: 210, H: 46},
		gameui.Rect{X: cx - 100, Y: y, W: 190, H: 46},
		gameui.Rect{X: cx + 130, Y: y, W: 160, H: 46}

}
