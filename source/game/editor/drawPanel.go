package editor

import "gokeen/engine/ui"

// drawPanel draws a standard editor panel background.
func drawPanel(b *ui.Batch, x, y, w, h float32) {

	b.Rect(x, y, w, h, ui.ColorPanel)
	b.Outline(x, y, w, h, 2, ui.RGB(0.22, 0.34, 0.42))

}
