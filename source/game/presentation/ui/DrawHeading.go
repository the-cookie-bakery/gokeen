package ui

import engineui "gokeen/engine/ui"

// DrawHeading uses the same stepped outline and extrusion as the wordmark.
func DrawHeading(b *engineui.Batch, cx, y, scale float32, title string) {

	unit := b.TypeScale(scale)
	stroke := max(1, unit*.36)
	for _, offset := range [][2]float32{{0, unit}, {-stroke, stroke}, {stroke, stroke}, {0, -stroke}, {-stroke, 0}, {stroke, 0}} {
		b.TextCentered(cx+offset[0], y+offset[1], unit, title, Ink)
	}
	b.TextCentered(cx, y+unit*.5, unit, title, Shadow)
	b.TextCentered(cx, y, unit, title, Gold)

}
