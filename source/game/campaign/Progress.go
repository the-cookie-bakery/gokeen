package campaign

// Progress is the serializable carry-over state of a campaign playthrough.
type Progress struct {
	LevelID          string   `json:"level_id,omitempty"`
	Order            []string `json:"order,omitempty"`
	Health           int      `json:"health,omitempty"`
	Ammo             int      `json:"ammo,omitempty"`
	Score            int      `json:"score,omitempty"`
	Lives            int      `json:"lives,omitempty"`
	PogoEnabled      bool     `json:"pogo_enabled,omitempty"`
	Keys             uint8    `json:"keys,omitempty"`
	CompletedLevels  []string `json:"completed_levels,omitempty"`
	Objectives       []string `json:"objectives,omitempty"`
	CampaignComplete bool     `json:"campaign_complete,omitempty"`
}
