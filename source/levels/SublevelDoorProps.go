package levels

type SublevelDoorProps struct {
	VolumeProps
	TargetLevel string `json:"target_level"`
	TargetSpawn string `json:"target_spawn,omitempty"`
	ReturnSpawn string `json:"return_spawn,omitempty"`
}
