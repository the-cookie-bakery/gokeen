package menu

import gameui "gokeen/game/presentation/ui"

func levelPanelRect(w, h float32) gameui.Rect {

	pw := float32(940)
	if pw > w-40 {
		pw = w - 40
	}
	ph := float32(680)
	if ph > h-30 {
		ph = h - 30
	}
	return gameui.Rect{X: w*0.5 - pw*0.5, Y: h*0.5 - ph*0.5, W: pw, H: ph}

}
