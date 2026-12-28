package ui

import engineui "gokeen/engine/ui"

// DrawPanel draws a standard menu panel.
func DrawPanel(b *engineui.Batch, x, y, w, h float32) {

	b.Rect(x, y+6, w, h, Ink)
	b.Rect(x, y, w, h, Panel)
	b.Outline(x, y, w, h, 4, Ink)
	b.Outline(x+4, y+4, w-8, h-8, 2, Edge)
	for _, corner := range [][2]float32{{x + 4, y + 4}, {x + w - 12, y + 4}, {x + 4, y + h - 12}, {x + w - 12, y + h - 12}} {
		b.Rect(corner[0], corner[1], 8, 8, Gold)
	}

}
