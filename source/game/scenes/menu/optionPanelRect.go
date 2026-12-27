package menu

import gameui "gokeen/game/presentation/ui"

func optionPanelRect(w, h float32) gameui.Rect {
	return gameui.Rect{X: w*0.5 - 380, Y: h*0.5 - 350, W: 760, H: 700}
}
