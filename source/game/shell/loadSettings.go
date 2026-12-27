package shell

import "gokeen/game/settings"

func loadSettings() gameSettings {
	return settings.Load()
}
