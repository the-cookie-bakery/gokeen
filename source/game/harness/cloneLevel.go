package gameharness

import "gokeen/levels"
import "encoding/json"

func cloneLevel(level *levels.Level) (*levels.Level, error) {

	data, err := json.Marshal(level)
	if err == nil {

		var cloned levels.Level
		if err := json.Unmarshal(data, &cloned); err == nil {
			return &cloned, nil
		} else {
			return nil, err
		}

	} else {
		return nil, err
	}

}
