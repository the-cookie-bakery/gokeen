package ui

import engineui "gokeen/engine/ui"

// DrawTextField draws a labeled single-line text field.
func DrawTextField(b *engineui.Batch, r Rect, label, value string, is_active bool, scale float32) {

	DrawInset(b, r, is_active)
	label_color := Hint
	if is_active == true {
		label_color = Gold
	}

	label_scale := b.TypeScale(scale * .8)
	label = b.FitLine(label, label_scale, r.W-12, false)
	b.Text(r.X+6, r.Y-RuneLineHeight(label_scale)-5, label_scale, label, label_color)
	scale = b.TypeScale(scale)
	shown := value
	if is_active == true {

		shown += "_"
	}

	b.Text(r.X+12, r.Y+(r.H-7*scale)*0.5, scale, b.FitLine(shown, scale, r.W-24, is_active), engineui.ColorWhite)

}
