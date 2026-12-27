package menu

import gameui "gokeen/game/presentation/ui"

func levelFormButtonRects(w, h float32) (gameui.Rect, gameui.Rect) {

	p := levelFormPanelRect(w, h)
	y := p.Y + p.H - 78
	return gameui.Rect{X: w*0.5 - 250, Y: y, W: 230, H: 48},
		gameui.Rect{X: w*0.5 + 20, Y: y, W: 230, H: 48}

}
