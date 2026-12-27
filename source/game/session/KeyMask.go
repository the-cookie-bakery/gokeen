package session

import "gokeen/levels"
import "strings"

// KeyMask returns the key bit for a keycard color, letter, or alias, or zero
// for unknown values.
func KeyMask(color string) uint8 {

	card, ok := levels.KeyCardByID(strings.ToLower(strings.TrimSpace(color)))
	if ok == true {

		switch card.ID {

		case "a":
			return KeyYellow

		case "b":
			return KeyRed

		case "c":
			return KeyGreen

		case "d":
			return KeyBlue

		case "e":
			return KeyMagenta

		case "f":
			return KeyOrange

		case "g":
			return KeyBrown

		case "h":
			return KeyCyan

		default:
			return 0

		}

	} else {
		return 0
	}

}
