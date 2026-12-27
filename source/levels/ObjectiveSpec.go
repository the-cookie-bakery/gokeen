package levels

// ObjectiveSpec defines one level objective shown in HUD/editor.
type ObjectiveSpec struct {
	ID          string `json:"id"`
	Description string `json:"description,omitempty"`
	Shared      bool   `json:"shared,omitempty"`
}
