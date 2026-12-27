package shell

import "gokeen/game/settings"

type gameSettings = settings.Settings

func defaultSettings() gameSettings {
	return settings.Default()
}

func loadSettings() gameSettings {
	return settings.Load()
}

func saveSettings(value gameSettings) {
	settings.Save(value)
}
