package hud

import "gokeen/engine/ui"

// drawMenuBackdrop fills the screen with a dark space/sci-fi gradient-like
// composition built from simple rectangles and a subtle perspective grid.
func DrawMenuBackdrop(b *ui.Batch, w, h float32) {

	b.Rect(0, 0, w, h, ui.RGB(0.025, 0.035, 0.06))
	// Horizontal bands.
	for i := 0; i < 12; i++ {

		t := float32(i) / 11
		c := ui.RGB(0.03+0.035*t, 0.045+0.045*t, 0.075+0.075*t)
		b.Rect(0, h*0.55*t, w, h*0.55/11+1, c)

	}
	// Floor grid in the lower part of the screen.
	horizon := h * 0.60
	for i := 0; i < 11; i++ {

		y := horizon + (h-horizon)*float32(i)/10
		b.Rect(0, y, w, 1, ui.RGBA(0.20, 0.42, 0.48, 0.28))

	}
	for i := -10; i <= 10; i++ {

		x_top := w*0.5 + float32(i)*w*0.03
		x_bottom := w*0.5 + float32(i)*w*0.12
		b.Line(x_top, horizon, x_bottom, h, 1, ui.RGBA(0.20, 0.42, 0.48, 0.20))

	}

}
