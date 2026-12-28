package hud

import "gokeen/engine/ui"
import gameui "gokeen/game/presentation/ui"

func DrawPauseOverlay(b *ui.Batch, w, h float32, selected int, mouse_x, mouse_y float32, subtitle string) {

	b.Rect(0, 0, w, h, gameui.Shade)
	pw, ph := float32(430), float32(300)
	px, py := w*0.5-pw*0.5, h*0.5-ph*0.5
	gameui.DrawPanel(b, px, py, pw, ph)
	gameui.DrawHeading(b, w*.5, py+26, 5, "PAUSED")
	b.TextCentered(w*0.5, py+78, 1.6, b.FitLine(subtitle, 1.6, pw-24, false), gameui.Hint)
	labels := []string{"RESUME", "LEAVE TO MENU"}
	for i, label := range labels {

		r := PauseButtonRect(w, h, i)
		hovered := i == selected || r.Contains(mouse_x, mouse_y)
		gameui.DrawButton(b, gameui.Rect(r), label, hovered, 3)

	}

}
