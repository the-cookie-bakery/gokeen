package levels

// Mode identifies the gameplay ruleset a level targets.
type Mode string

const (
	ModeArena    Mode = "arena"
	ModeCoop     Mode = "coop"
	ModeCampaign Mode = "campaign"
)

const (
	ViewFirstPerson ViewMode = "first_person"
	ViewThirdPerson ViewMode = "third_person"
)
