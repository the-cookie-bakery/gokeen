package levels

// ValidKeyColor reports whether a key/door color is supported.
func ValidKeyColor(key string) bool {
	switch key {

	case "blue", "yellow", "red", "green":
		return true

	default:
		return false

	}
}
