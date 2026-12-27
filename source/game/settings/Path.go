package settings

import "os"
import "path/filepath"

// Path returns the user configuration path.
func Path() (string, error) {

	dir, err := os.UserConfigDir()
	if err == nil {

		return filepath.Join(dir, "gokeen", "settings.json"), nil
	} else {

		return "", err
	}

}
