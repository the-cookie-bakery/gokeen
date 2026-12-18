package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type gameSettings struct {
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

func defaultSettings() gameSettings {
	return gameSettings{
		MasterVolume: 1.0, SFXVolume: 1.0, AmbienceVolume: 0.7,
		Gore: 2, MouseSensitivity: 1.0,
		Exposure: 0.9, Bloom: true, FXAA: true, Shadows: true, SSAO: true,
	}
}

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "gokeen", "settings.json"), nil
}

func loadSettings() gameSettings {
	s := defaultSettings()
	path, err := settingsPath()
	if err != nil {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	_ = json.Unmarshal(data, &s)
	return s.clamped()
}

func (s gameSettings) clamped() gameSettings {
	clampVol := func(v float32) float32 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	s.MasterVolume = clampVol(s.MasterVolume)
	s.SFXVolume = clampVol(s.SFXVolume)
	s.AmbienceVolume = clampVol(s.AmbienceVolume)
	if s.Gore < 0 {
		s.Gore = 0
	}
	if s.Gore > 2 {
		s.Gore = 2
	}
	if s.MouseSensitivity <= 0.1 {
		s.MouseSensitivity = defaultSettings().MouseSensitivity
	}
	if s.MouseSensitivity > 3 {
		s.MouseSensitivity = 3
	}
	if s.Exposure < 0.5 {
		s.Exposure = defaultSettings().Exposure
	}
	if s.Exposure > 2.5 {
		s.Exposure = 2.5
	}
	return s
}

func saveSettings(s gameSettings) {
	path, err := settingsPath()
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	data = append(data, '\n')
	_ = os.WriteFile(path, data, 0o644)
}

func (g *gameRuntime) applySettings(s gameSettings) {
	g.settings = s.clamped()
	if g.audio != nil {
		g.audio.SetVolumes(g.settings.MasterVolume, g.settings.SFXVolume, 0.85, g.settings.AmbienceVolume)
	}
	if g.renderer != nil {
		g.renderer.SetPostSettings(g.settings.Exposure, g.settings.Bloom, g.settings.FXAA)
		g.renderer.SetShadowsEnabled(g.settings.Shadows)
		g.renderer.SetSSAOEnabled(g.settings.SSAO)
	}
	saveSettings(g.settings)
}
