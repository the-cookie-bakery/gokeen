package ui

import engineui "gokeen/engine/ui"

func DrawInset(b *engineui.Batch, r Rect, is_active bool) {

	border := Edge
	if is_active == true {
		border = Gold
	}
	b.Rect(r.X, r.Y, r.W, r.H, Inset)
	b.Outline(r.X, r.Y, r.W, r.H, 2, border)

}
