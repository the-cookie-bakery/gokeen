package editor

import "gokeen/engine/ui"

// drawButton draws a standard editor button.
func drawButton(b *ui.Batch, r Rect, label string, is_hovered bool, scale float32) {

	fill := ui.RGBA(0.10, 0.14, 0.20, 0.95)
	border := ui.RGB(0.32, 0.38, 0.46)
	text := ui.ColorWhite
	if is_hovered == true {

		fill = ui.RGBA(0.16, 0.36, 0.40, 0.98)
		border = ui.ColorLine
		text = ui.ColorGold

	}

	b.Rect(r.X, r.Y, r.W, r.H, fill)
	b.Outline(r.X, r.Y, r.W, r.H, 2, border)
	tw := ui.TextWidth(label, scale)
	b.Text(r.X+(r.W-tw)*0.5, r.Y+(r.H-7*scale)*0.5, scale, label, text)

}
