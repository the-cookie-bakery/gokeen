package levels

// ElevatorWaypoint is one stop on an elevator's route. Position is the
// absolute centre of the platform volume.
type ElevatorWaypoint struct {
	Position Vec3    `json:"position"`
	Wait     float32 `json:"wait,omitempty"`
}
