package menu

import gameui "gokeen/game/presentation/ui"

func optionBackRect(w, h float32) gameui.Rect {
	return gameui.Rect{X: w*0.5 - 110, Y: h*0.5 + 212, W: 220, H: 44}
}
