package levels

type TransportDoorProps struct {
	VolumeProps
	Link           string `json:"link,omitempty"`
	TargetPosition *Vec3  `json:"target_position,omitempty"`
	TargetRotation *Euler `json:"target_rotation,omitempty"`
	// ExitPosition and ExitRotation describe the arrival gateway of THIS door:
	// where an actor emerges when sent here by another linked door.
	ExitPosition *Vec3   `json:"exit_position,omitempty"`
	ExitRotation *Euler  `json:"exit_rotation,omitempty"`
	Cooldown     float32 `json:"cooldown,omitempty"`
}
