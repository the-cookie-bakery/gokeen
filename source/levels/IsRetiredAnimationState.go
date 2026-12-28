package levels

// IsRetiredAnimationState reports whether a clip state name is a legacy alias
// that must not be referenced by game code or authored assets.
func IsRetiredAnimationState(name string) bool {
	switch name {

	case "roll", "shoot", "fire", "bite", "slash", "scan", "think2", "lunge", "spit":
		return true

	default:
		return false

	}
}
