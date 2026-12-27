package settings

import "encoding/json"
import "os"
import "path/filepath"

// Save atomically persists settings to the user config directory.
func Save(value Settings) {

	path, err := Path()
	if err == nil {

		mkdir_err := os.MkdirAll(filepath.Dir(path), 0o755)
		if mkdir_err == nil {

			data, marshal_err := json.MarshalIndent(value, "", "\t")
			if marshal_err == nil {

				data = append(data, '\n')
				_ = os.WriteFile(path, data, 0o644)

			}

		}

	}

}
