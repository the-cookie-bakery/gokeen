package settings

import "encoding/json"
import "os"

// Load reads settings from disk with clamped defaults on error.
func Load() Settings {

	result := Default()
	path, err := Path()
	if err == nil {

		data, read_err := os.ReadFile(path)
		if read_err == nil {

			_ = json.Unmarshal(data, &result)
			result = result.Clamp()

		}

	}

	return result

}
