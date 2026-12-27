package hud

import "gokeen/engine/ui"
import "gokeen/game/session"
import "fmt"

// DrawObjectives renders a compact objective tracker panel.
func DrawObjectives(b *ui.Batch, w, h float32, objectives []session.ObjectiveView) {

	if b == nil || w <= 0 || h <= 0 || len(objectives) == 0 {

		return
	}

	lines := len(objectives)
	if lines > 6 {

		lines = 6
	}

	panel_h := float32(38 + lines*22)
	panel(b, 28, 108, 300, panel_h)
	b.Text(42, 118, 1.7, "OBJECTIVES", ui.ColorDim)
	for i := 0; i < lines; i++ {

		objective := objectives[i]
		mark := "[ ]"
		color := ui.ColorWhite
		if objective.Completed == true {

			mark = "[X]"
			color = ui.ColorGreen

		}

		label := objective.Description
		if label == "" {

			label = objective.ID
		}

		if len(label) > 30 {

			label = label[:30] + "..."
		}

		b.Text(42, 140+float32(i)*22, 1.5, fmt.Sprintf("%s %s", mark, label), color)

	}

}
