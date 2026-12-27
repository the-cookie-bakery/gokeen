package levels

type CheckpointProps struct {
	VolumeProps
	SaveState *bool `json:"save_state,omitempty"`
}

func (p CheckpointProps) SavesState() bool {
	return p.SaveState == nil || *p.SaveState
}
