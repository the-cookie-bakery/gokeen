package netplay

import "strings"

func cleanName(name string) string {

	name = strings.TrimSpace(name)
	if name != "" {

		runes := []rune(name)
		if len(runes) > 20 {
			runes = runes[:20]
		}
		return string(runes)

	} else {
		return "Player"
	}

}
