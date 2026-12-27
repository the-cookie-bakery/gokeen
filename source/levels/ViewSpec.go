package levels

// ViewSpec describes level-level camera defaults and allowed perspectives.
// Runtime scripting may still request transitions between supported rigs.
type ViewSpec struct {
	Default ViewMode   `json:"default,omitempty"`
	Allowed []ViewMode `json:"allowed,omitempty"`
	Toggle  *bool      `json:"toggle,omitempty"`
}
