package settings

// Settings stores persisted user preferences.
type Settings struct {
	MasterVolume     float32 `json:"master_volume"`
	SFXVolume        float32 `json:"sfx_volume"`
	AmbienceVolume   float32 `json:"ambience_volume"`
	Gore             int     `json:"gore"` // 0 off, 1 reduced, 2 full
	MouseSensitivity float32 `json:"mouse_sensitivity"`
	Exposure         float32 `json:"exposure"`
	Bloom            bool    `json:"bloom"`
	FXAA             bool    `json:"fxaa"`
	Shadows          bool    `json:"shadows"`
	SSAO             bool    `json:"ssao"`
}

// Clamp constrains settings to supported ranges.
func (s Settings) Clamp() Settings {

	s.MasterVolume = max(float32(0), min(float32(1), s.MasterVolume))
	s.SFXVolume = max(float32(0), min(float32(1), s.SFXVolume))
	s.AmbienceVolume = max(float32(0), min(float32(1), s.AmbienceVolume))
	if s.Gore < 0 {

		s.Gore = 0
	} else if s.Gore > 2 {

		s.Gore = 2
	}

	defaults := Default()
	if s.MouseSensitivity <= 0.1 {

		s.MouseSensitivity = defaults.MouseSensitivity
	} else if s.MouseSensitivity > 3 {

		s.MouseSensitivity = 3
	}

	if s.Exposure < 0.5 {

		s.Exposure = defaults.Exposure
	} else if s.Exposure > 2.5 {

		s.Exposure = 2.5
	}

	return s

}
