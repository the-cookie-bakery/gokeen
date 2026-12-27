package levels

import "encoding/json"
import "errors"

func Marshal(level *Level) ([]byte, error) {

	if level != nil {

		data, err := json.MarshalIndent(level, "", "\t")
		if err == nil {
			return append(data, '\n'), nil
		} else {
			return nil, err
		}

	} else {
		return nil, errors.New("nil level")
	}

}
