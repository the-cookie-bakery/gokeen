package menu

import gameui "gokeen/game/presentation/ui"

func joinListRect(w, h float32) gameui.Rect {

	cx := w * 0.5
	return gameui.Rect{X: cx - 350, Y: h*0.5 - 22, W: 700, H: 250}

}
