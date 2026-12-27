package levels

// ElevatorProps describes a solid moving platform. Path is the preferred
// multi-waypoint route; TargetPosition is the legacy single-waypoint form.
type ElevatorProps struct {
	VolumeProps
	Path           []ElevatorWaypoint `json:"path,omitempty"`
	TargetPosition Vec3               `json:"target_position"`
	Activation     string             `json:"activation,omitempty"`
	Mode           string             `json:"mode,omitempty"`
	Speed          float32            `json:"speed,omitempty"`
	Wait           float32            `json:"wait,omitempty"`
}
