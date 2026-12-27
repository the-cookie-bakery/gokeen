package levels

// ShowcaseProps describes a decorative rendered character with a selected
// animation state. Showcase entities do not simulate gameplay, AI, or events.
type ShowcaseProps struct {
	Kind  string  `json:"kind"`
	State string  `json:"state,omitempty"`
	Phase float32 `json:"phase,omitempty"`
}
