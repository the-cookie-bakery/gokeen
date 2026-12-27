package settings

// Default returns default settings.
func Default() Settings {
	return Settings{
		MasterVolume: 1.0, SFXVolume: 1.0, AmbienceVolume: 0.7,
		Gore: 2, MouseSensitivity: 1.0,
		Exposure: 0.9, Bloom: true, FXAA: true, Shadows: true, SSAO: true,
	}
}
