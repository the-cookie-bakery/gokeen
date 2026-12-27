package menu

import "gokeen/assets"
import "strings"

func styleSortRank(s assets.Style) (group int, episode int, name string) {
	switch {

	case s.Series == "keen" && s.Episode >= 1 && s.Episode <= 6:
		return 0, s.Episode, s.Name

	case strings.HasPrefix(s.Series, "keen"):
		return 1, s.Episode, s.Name

	case string(s.ID) == "arena":
		return 2, 0, s.Name

	default:
		return 3, s.Episode, s.Name

	}
}
