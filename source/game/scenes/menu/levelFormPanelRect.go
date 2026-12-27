package menu

import gameui "gokeen/game/presentation/ui"

func levelFormPanelRect(w, h float32) gameui.Rect {

	pw := float32(740)
	if pw > w-40 {
		pw = w - 40
	}
	return gameui.Rect{X: w*0.5 - pw*0.5, Y: h*0.5 - 210, W: pw, H: 420}

}
