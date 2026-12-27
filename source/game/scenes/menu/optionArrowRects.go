package menu

import gameui "gokeen/game/presentation/ui"

func optionArrowRects(w, h float32, index int) (gameui.Rect, gameui.Rect) {

	cx := w * 0.5
	y := optionRowY(w, h, index) - 4
	return gameui.Rect{X: cx + 86, Y: y, W: 48, H: 38}, gameui.Rect{X: cx + 274, Y: y, W: 48, H: 38}

}
