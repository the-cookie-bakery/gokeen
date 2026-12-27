package levels

func DefaultTileLight(light_type string, is_visible bool) TileLightConfig {
	switch light_type {

	case LightCool:
		return TileLightConfig{Type: LightCool, Visible: is_visible, Color: RGBColor{0.36, 0.86, 1.0}, Intensity: 1.4, Range: 10}

	case LightAlien:
		return TileLightConfig{Type: LightAlien, Visible: is_visible, Color: RGBColor{0.72, 0.40, 1.0}, Intensity: 1.4, Range: 10}

	default:
		return TileLightConfig{Type: LightWarm, Visible: is_visible, Color: RGBColor{1.0, 0.82, 0.52}, Intensity: 1.5, Range: 10}

	}
}
