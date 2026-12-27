package ui

import engineui "gokeen/engine/ui"

// DrawTextField draws a labeled single-line text field.
func DrawTextField(b *engineui.Batch, r Rect, label, value string, is_active bool, scale float32) {

	border := engineui.RGB(0.30, 0.36, 0.44)
	label_color := engineui.ColorDim
	value_color := engineui.ColorWhite
	if is_active == true {

		border = engineui.ColorLine
		label_color = engineui.ColorGold
		value_color = engineui.ColorWhite

	}

	b.Rect(r.X, r.Y, r.W, r.H, engineui.RGBA(0.02, 0.035, 0.055, 0.96))
	b.Outline(r.X, r.Y, r.W, r.H, 2, border)
	b.Text(r.X+12, r.Y-RuneLineHeight(scale)*0.5-4, scale*0.8, label, label_color)
	shown := value
	if is_active == true {

		shown += "_"
	}

	b.Text(r.X+12, r.Y+(r.H-7*scale)*0.5, scale, shown, value_color)

}
