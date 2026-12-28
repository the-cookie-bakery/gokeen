package gameharness

import "encoding/json"

func objectSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object"}`)
}
