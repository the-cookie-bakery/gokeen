package harness

import "encoding/json"

// Call is a tool invocation. ExpectedRevision may be supplied in the call or
// inside write arguments; both must agree when both are present.
type Call struct {
	Tool             string          `json:"tool"`
	Args             json.RawMessage `json:"args"`
	ExpectedRevision *Revision       `json:"expected_revision,omitempty"`
	IdempotencyKey   string          `json:"idempotency_key,omitempty"`
}
