package assets

import "bytes"
import "encoding/json"
import "fmt"

func LoadStyle(data []byte) (*Style, error) {

	var s Style
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err == nil {
		if err := s.Validate(); err == nil {
			return &s, nil
		} else {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("assets.LoadStyle: Decode style: %w", err)
	}

}
