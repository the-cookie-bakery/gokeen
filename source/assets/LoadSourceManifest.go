package assets

import "bytes"
import "encoding/json"
import "fmt"

func LoadSourceManifest(data []byte) (*SourceManifest, error) {

	var m SourceManifest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err == nil {
		if err := m.Validate(); err == nil {
			return &m, nil
		} else {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("assets.LoadSourceManifest: Decode source manifest: %w", err)
	}

}
