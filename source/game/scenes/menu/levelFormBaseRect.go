package menu

import gameui "gokeen/game/presentation/ui"

func levelFormBaseRect(w, h float32) gameui.Rect {

	p := levelFormPanelRect(w, h)
	return gameui.Rect{X: p.X + 80, Y: p.Y + 236, W: p.W - 260, H: 46}

}
