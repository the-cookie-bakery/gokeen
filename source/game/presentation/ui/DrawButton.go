package ui

import engineui "gokeen/engine/ui"

// DrawButton draws a standard menu button.
func DrawButton(b *engineui.Batch, r Rect, label string, is_hovered bool, scale float32) {

	fill := Button
	rim := Edge
	text := engineui.ColorWhite
	if is_hovered == true {

		fill = Gold
		rim = engineui.RGB(1, .94, .62)
		text = Ink

	}

	b.Rect(r.X, r.Y+4, r.W, r.H, Ink)
	b.Rect(r.X, r.Y, r.W, r.H, fill)
	b.Outline(r.X, r.Y, r.W, r.H, 2, Ink)
	b.Rect(r.X+2, r.Y+2, r.W-4, 2, rim)
	scale = b.TypeScale(scale)
	label = b.FitLine(label, scale, r.W-16, false)
	b.TextCentered(r.X+r.W*.5, r.Y+(r.H-7*scale)*.5, scale, label, text)

}
