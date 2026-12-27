package shell

import "gokeen/game/settings"

func saveSettings(value gameSettings) {
	settings.Save(value)
}
