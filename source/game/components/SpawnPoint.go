package components

// SpawnPoint marks a player or alien spawn location.
type SpawnPoint struct {
	Kind string
	Slot int
	Yaw  float32
}
