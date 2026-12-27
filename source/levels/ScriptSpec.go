package levels

import "encoding/json"

// ScriptSpec embeds one script module document (id + rules) in a level.
type ScriptSpec struct {
	ID     string          `json:"id"`
	Module json.RawMessage `json:"module"`
}
