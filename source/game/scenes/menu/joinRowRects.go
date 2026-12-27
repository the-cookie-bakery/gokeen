package menu

import gameui "gokeen/game/presentation/ui"

func joinRowRects(w, h float32, count int) []gameui.Rect {

	panel := joinListRect(w, h)
	rows := make([]gameui.Rect, count)
	for i := range rows {

		if i >= 5 {
			break
		}
		rows[i] = gameui.Rect{X: panel.X + 12, Y: panel.Y + 42 + float32(i)*38, W: panel.W - 24, H: 34}

	}
	return rows[:minInt(len(rows), 5)]

}
