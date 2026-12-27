package levels

const FormatVersion = 3

// Level runtime mode. All levels run on the session runtime; the legacy
// third-person controller has been retired.
const (
	RuntimeSession = "session"
)

const (
	LightDirectional LightType = "directional"
	LightPoint       LightType = "point"
	LightSpot        LightType = "spot"
)
