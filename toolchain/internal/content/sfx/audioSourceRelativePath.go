package sfx

import "strings"

func audioSourceRelativePath(group, name string) string {
	switch group {

	case "character":
		return "characters/keen/" + name + ".wav"

	case "enemy":
		switch {

		case strings.HasPrefix(name, "yorp_"):
			return "enemies/yorp/" + name + ".wav"

		case strings.HasPrefix(name, "garg_"):
			return "enemies/garg/" + name + ".wav"

		}
		return "enemies/" + name + ".wav"

	case "weapon":
		return "items/gun/" + name + ".wav"

	default:
		return "audio/" + group + "/" + name + ".wav"

	}
}
