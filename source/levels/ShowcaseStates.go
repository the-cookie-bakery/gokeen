package levels

// ShowcaseStates returns the selectable animation states for a showcase kind.
func ShowcaseStates(kind string) []string {

	switch kind {

	case "keen":
		return []string{"idle", "walk", "run", "jump", "land", "attack", "hurt", "die"}

	case "yorp":
		return []string{"idle", "walk", "run", "think", "alert", "attack", "hurt", "conk", "die"}

	case "robot":
		return []string{"idle", "walk", "run", "think", "alert", "aim", "attack", "hurt", "die", "dead"}

	case "garg":
		return []string{"idle", "walk", "run", "think", "alert", "attack", "hurt", "die", "dead"}

	case "vorticon_guard", "vorticon_ninja":
		return []string{"idle", "walk", "run", "jump", "land", "attack", "hurt", "die"}
	case "vorticon", "vorticon_grunt":
		return []string{"idle", "walk", "run", "jump", "land", "aim", "attack", "hurt", "die"}
	case "vorticon_woman":
		return []string{"idle", "walk", "run", "jump", "land", "attack", "hurt", "die"}

	default:
		return nil

	}

}
