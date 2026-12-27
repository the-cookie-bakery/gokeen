package arena

import "gokeen/levels"

// ScoreLabels chooses mode-specific score strip labels.
func ScoreLabels(mode levels.Mode) (string, string) {
	switch mode {

	case levels.ModeCampaign:
		return "SCORE", "FOES"

	case levels.ModeCoop:
		return "TEAM", "ALIENS"

	default:
		return "KEENS", "ALIENS"

	}
}
