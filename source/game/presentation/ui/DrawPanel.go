package ui

import engineui "gokeen/engine/ui"

// DrawPanel draws a standard menu panel.
func DrawPanel(b *engineui.Batch, x, y, w, h float32) {

	b.Rect(x, y, w, h, engineui.ColorPanel)
	b.Outline(x, y, w, h, 2, engineui.RGB(0.22, 0.34, 0.42))

}
