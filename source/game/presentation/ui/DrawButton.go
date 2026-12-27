package ui

import engineui "gokeen/engine/ui"

// DrawButton draws a standard menu button.
func DrawButton(b *engineui.Batch, r Rect, label string, is_hovered bool, scale float32) {

	fill := engineui.RGBA(0.10, 0.14, 0.20, 0.95)
	border := engineui.RGB(0.32, 0.38, 0.46)
	text := engineui.ColorWhite
	if is_hovered == true {

		fill = engineui.RGBA(0.16, 0.36, 0.40, 0.98)
		border = engineui.ColorLine
		text = engineui.ColorGold

	}

	b.Rect(r.X, r.Y, r.W, r.H, fill)
	b.Outline(r.X, r.Y, r.W, r.H, 2, border)
	tw := engineui.TextWidth(label, scale)
	b.Text(r.X+(r.W-tw)*0.5, r.Y+(r.H-7*scale)*0.5, scale, label, text)

}
