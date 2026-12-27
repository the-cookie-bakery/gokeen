package levels

// ValidMode reports whether mode is one of the supported level modes.
func ValidMode(mode Mode) bool {
	switch mode {

	case ModeArena, ModeCoop, ModeCampaign:
		return true

	default:
		return false

	}
}
