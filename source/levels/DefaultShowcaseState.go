package levels

// DefaultShowcaseState returns the idle state for a showcase kind.
func DefaultShowcaseState(kind string) string {

	switch kind {

	case "keen":
		return "idle"

	case "yorp":
		return "think"

	case "garg":
		return "think"

	case "robot", "vorticon", "vorticon_guard", "vorticon_grunt", "vorticon_ninja", "vorticon_woman":
		return "idle"

	default:
		return ""

	}

}
