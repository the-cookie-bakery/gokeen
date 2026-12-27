package menu

import gameui "gokeen/game/presentation/ui"

func lobbyButtonRects(w, h float32, is_host bool) (gameui.Rect, gameui.Rect) {

	y := h*0.5 + 205
	if is_host == false {
		return gameui.Rect{}, gameui.Rect{X: w*0.5 - 110, Y: y, W: 220, H: 52}
	} else {
		return gameui.Rect{X: w*0.5 - 240, Y: y, W: 220, H: 52}, gameui.Rect{X: w*0.5 + 20, Y: y, W: 220, H: 52}
	}

}
