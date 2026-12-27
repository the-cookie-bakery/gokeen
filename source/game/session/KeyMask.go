package session

// KeyMask returns the key bit for a color name, or zero for unknown colors.
func KeyMask(color string) uint8 {
	switch color {

	case "blue":
		return KeyBlue

	case "yellow":
		return KeyYellow

	case "red":
		return KeyRed

	case "green":
		return KeyGreen

	default:
		return 0

	}
}
