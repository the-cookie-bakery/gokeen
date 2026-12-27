package levels

import "encoding/json"

func decodeAs[T any](raw json.RawMessage) (any, error) {

	var props T
	if err := decodeStrict(raw, &props); err == nil {
		return props, nil
	} else {
		return nil, err
	}

}
