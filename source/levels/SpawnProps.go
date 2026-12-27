package levels

type SpawnProps struct {
	// Slot is 1..4 for Keen/co-op spawnpoints. Zero means "use list order" for
	// older levels whose spawn entities predate explicit slots.
	Slot int `json:"slot,omitempty"`
}
