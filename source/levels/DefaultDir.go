package levels

import "os"
import "path/filepath"
import "strings"

// DefaultDir picks the editable project level directory. GOKEEN_LEVELS_DIR
// overrides the search, so tests and custom builds can point anywhere.
func DefaultDir() string {

	if v := strings.TrimSpace(os.Getenv("GOKEEN_LEVELS_DIR")); v == "" {

		for _, candidate := range []string{"levels/data", filepath.Join("source", "levels", "data")} {
			if info, err := os.Stat(candidate); err == nil && info.IsDir() {
				return candidate
			}
		}
		return filepath.Join("levels", "data")

	} else {
		return v
	}

}
