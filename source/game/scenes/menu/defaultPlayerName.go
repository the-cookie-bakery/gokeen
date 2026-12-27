package menu

import "os"
import "strings"

func defaultPlayerName() string {

	if v := strings.TrimSpace(os.Getenv("USER")); v == "" {
		return "Player"
	} else {
		return v
	}

}
