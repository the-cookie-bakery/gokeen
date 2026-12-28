package harness

import "encoding/json"

// Operation is one mutation inside a batch. Target is a stable logical handle,
// never a runtime entity or ECS identifier. Payload is validated by the
// backend according to Kind.
type Operation struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	Target  string          `json:"target,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}
