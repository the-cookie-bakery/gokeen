package campaign

import "os"
import "path/filepath"

// DefaultPath returns the campaign save file path.
func DefaultPath() (string, error) {

	override := os.Getenv("GOKEEN_CAMPAIGN_PATH")
	dir, err := os.UserConfigDir()
	if override != "" {

		return override, nil
	} else if err == nil {

		return filepath.Join(dir, "gokeen", "campaign.json"), nil
	} else {

		return "", err
	}

}
