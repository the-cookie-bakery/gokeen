package session

// KeyCardID returns the canonical A-H card ID for a key mask bit.
func KeyCardID(mask uint8) string {

	switch mask {

	case KeyYellow:
		return "a"

	case KeyRed:
		return "b"

	case KeyGreen:
		return "c"

	case KeyBlue:
		return "d"

	case KeyMagenta:
		return "e"

	case KeyOrange:
		return "f"

	case KeyBrown:
		return "g"

	case KeyCyan:
		return "h"

	default:
		return ""

	}

}
