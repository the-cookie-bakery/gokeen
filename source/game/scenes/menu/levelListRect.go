package menu

import gameui "gokeen/game/presentation/ui"

func levelListRect(w, h float32) gameui.Rect {

	p := levelPanelRect(w, h)
	return gameui.Rect{X: p.X + 22, Y: p.Y + 80, W: p.W - 430, H: p.H - 142}

}
