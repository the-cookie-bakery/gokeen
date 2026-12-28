package levels

// ShowcaseSignProps selects a labelled sign mesh for the passive showcase
// gallery. State must be one of the canonical animation state names.
type ShowcaseSignProps struct {
	State string `json:"state"`
}
