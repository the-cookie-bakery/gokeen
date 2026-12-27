package levels

const (
	ElevatorActivationRider  = "rider"
	ElevatorActivationSwitch = "switch"
	ElevatorActivationAuto   = "auto"

	ElevatorModePingPong = "ping_pong"
	ElevatorModeLoop     = "loop"
)

// Typed gameplay entity properties. Runtime spawning, validation, the level
// checker, and the editor all decode through the built-in registry so they
// agree on the schema.
