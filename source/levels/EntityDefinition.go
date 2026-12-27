package levels

import "encoding/json"

type EntityDefinition struct {
	Type        string
	DisplayName string
	Category    string
	Decode      func(json.RawMessage) (any, error)
}
