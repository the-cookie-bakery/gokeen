package menu

import gameui "gokeen/game/presentation/ui"

func levelRowRects(w, h float32, scroll, count int) []gameui.Rect {

	list := levelListRect(w, h)
	visible := levelVisibleRows(w, h)
	rects := make([]gameui.Rect, 0, visible)
	for i := 0; i < visible && scroll+i < count; i++ {
		rects = append(rects, gameui.Rect{X: list.X + 8, Y: list.Y + 8 + float32(i)*40, W: list.W - 16, H: 36})
	}
	return rects

}
