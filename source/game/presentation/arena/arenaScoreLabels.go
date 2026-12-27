package arena

import "gokeen/levels"

// arenaScoreLabels chooses mode-specific score strip labels.
func arenaScoreLabels(mode levels.Mode) (string, string) {
	switch mode {

	case levels.ModeCampaign:
		return "SCORE", "FOES"

	case levels.ModeCoop:
		return "TEAM", "ALIENS"

	default:
		return "KEENS", "ALIENS"

	}
}
