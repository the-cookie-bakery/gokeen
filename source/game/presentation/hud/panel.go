package hud

import "gokeen/engine/ui"

// panel draws a standard HUD panel background.
func panel(b *ui.Batch, x, y, w, h float32) {

	b.Rect(x, y, w, h, ui.ColorPanel)
	b.Outline(x, y, w, h, 2, ui.RGB(0.22, 0.34, 0.42))

}
