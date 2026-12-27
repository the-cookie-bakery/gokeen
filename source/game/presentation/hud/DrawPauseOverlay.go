package hud

import "gokeen/engine/ui"

func DrawPauseOverlay(b *ui.Batch, w, h float32, selected int, mouse_x, mouse_y float32, subtitle string) {

	b.Rect(0, 0, w, h, ui.RGBA(0.01, 0.02, 0.035, 0.62))
	pw, ph := float32(430), float32(300)
	px, py := w*0.5-pw*0.5, h*0.5-ph*0.5
	panel(b, px, py, pw, ph)
	b.TextCentered(w*0.5, py+26, 5, "PAUSED", ui.ColorWhite)
	b.TextCentered(w*0.5, py+78, 1.6, subtitle, ui.ColorDim)
	labels := []string{"RESUME", "LEAVE TO MENU"}
	for i, label := range labels {

		r := PauseButtonRect(w, h, i)
		hovered := i == selected || r.Contains(mouse_x, mouse_y)
		button(b, r, label, hovered, 2.5)

	}

}
