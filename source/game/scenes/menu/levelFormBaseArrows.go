package menu

import gameui "gokeen/game/presentation/ui"

func levelFormBaseArrows(w, h float32) (gameui.Rect, gameui.Rect) {

	p := levelFormPanelRect(w, h)
	y := p.Y + 236
	return gameui.Rect{X: p.X + p.W - 170, Y: y, W: 48, H: 46},
		gameui.Rect{X: p.X + p.W - 114, Y: y, W: 48, H: 46}

}
