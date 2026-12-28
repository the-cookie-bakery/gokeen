package campaign

import "encoding/json"
import "os"

// LoadState loads persisted campaign progress or returns a fresh state.
func LoadState() *State {

	path, err := DefaultPath()
	if err == nil {

		data, read_err := os.ReadFile(path)
		if read_err == nil {

			progress := DefaultProgress()
			if json.Unmarshal(data, &progress) == nil {
				return NewState(progress, path)
			} else {
				return NewState(DefaultProgress(), path)
			}

		}

		return NewState(DefaultProgress(), path)

	}

	return NewState(DefaultProgress(), "")

}
