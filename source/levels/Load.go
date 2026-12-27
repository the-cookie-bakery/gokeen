package levels

import "encoding/json"
import "fmt"

func Load(data []byte, resolver AssetResolver, registry *Registry) (*Level, error) {

	var level Level
	if err := json.Unmarshal(data, &level); err == nil {
		if err := level.Validate(resolver, registry); err == nil {
			return &level, nil
		} else {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("levels.Load: Decode level: %w", err)
	}

}
