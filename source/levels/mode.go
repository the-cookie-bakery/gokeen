package levels

// Mode identifies the gameplay ruleset a level targets.
type Mode string

const (
	ModeArena    Mode = "arena"
	ModeCoop     Mode = "coop"
	ModeCampaign Mode = "campaign"
)

// ValidMode reports whether mode is one of the supported level modes.
func ValidMode(mode Mode) bool {
	switch mode {
	case ModeArena, ModeCoop, ModeCampaign:
		return true
	default:
		return false
	}
}

// EffectiveMode returns the declared level mode, inferring arena when omitted.
func (l *Level) EffectiveMode() Mode {
	if l == nil {

		return ModeArena
	}

	if l.Mode != "" {

		return l.Mode
	}

	return ModeArena
}

// ViewMode identifies a camera perspective.
type ViewMode string

const (
	ViewFirstPerson ViewMode = "first_person"
	ViewThirdPerson ViewMode = "third_person"
)

// ValidViewMode reports whether mode is a supported camera perspective.
func ValidViewMode(mode ViewMode) bool {
	return mode == ViewFirstPerson || mode == ViewThirdPerson
}

// ViewSpec describes level-level camera defaults and allowed perspectives.
// Runtime scripting may still request transitions between supported rigs.
type ViewSpec struct {
	Default ViewMode   `json:"default,omitempty"`
	Allowed []ViewMode `json:"allowed,omitempty"`
	Toggle  *bool      `json:"toggle,omitempty"`
}
