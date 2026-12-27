package levels

func ValidLightType(light_type string) bool {
	switch light_type {

	case LightWarm, LightCool, LightAlien:
		return true

	default:
		return false

	}
}
