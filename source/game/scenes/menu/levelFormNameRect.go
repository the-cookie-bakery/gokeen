package menu

import gameui "gokeen/game/presentation/ui"

func levelFormNameRect(w, h float32) gameui.Rect {

	p := levelFormPanelRect(w, h)
	return gameui.Rect{X: p.X + 80, Y: p.Y + 120, W: p.W - 160, H: 50}

}
