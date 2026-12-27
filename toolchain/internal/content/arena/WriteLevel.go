package arena

import "encoding/json"
import "fmt"
import "gokeen/levels"
import "os"
import "path/filepath"

func WriteLevel(path string, resolver levels.AssetResolver) error {

	lvl := BuildLevel()
	if err := lvl.Validate(resolver, nil); err == nil {

		data, err := json.MarshalIndent(lvl, "", "\t")
		if err == nil {

			data = append(data, '\n')
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
				return os.WriteFile(path, data, 0o644)
			} else {
				return err
			}

		} else {
			return err
		}

	} else {
		return fmt.Errorf("arena.WriteLevel: Arena level is invalid: %w", err)
	}

}
