package hud

import "gokeen/engine/ui"

func keyCardColor(card_id string) ui.Color {

	switch card_id {

	case "a":
		return ui.RGB(255.0/255.0, 238.0/255.0, 132.0/255.0)

	case "b":
		return ui.RGB(230.0/255.0, 70.0/255.0, 58.0/255.0)

	case "c":
		return ui.RGB(99.0/255.0, 171.0/255.0, 63.0/255.0)

	case "d":
		return ui.RGB(77.0/255.0, 104.0/255.0, 133.0/255.0)

	case "e":
		return ui.RGB(204.0/255.0, 47.0/255.0, 124.0/255.0)

	case "f":
		return ui.RGB(255.0/255.0, 137.0/255.0, 50.0/255.0)

	case "g":
		return ui.RGB(189.0/255.0, 106.0/255.0, 98.0/255.0)

	default:
		return ui.RGB(146.0/255.0, 232.0/255.0, 193.0/255.0)

	}

}
