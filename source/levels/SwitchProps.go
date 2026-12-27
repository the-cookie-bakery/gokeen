package levels

// SwitchProps links a triggerable switch to a key door or elevator.
type SwitchProps struct {
	VolumeProps
	Link     string  `json:"link"`
	Cooldown float32 `json:"cooldown,omitempty"`
	Once     bool    `json:"once,omitempty"`
}
