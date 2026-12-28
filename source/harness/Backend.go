package harness

import "encoding/json"

// Backend supplies tools and world-specific validation. It owns concurrency
// around staging and commit. All operations in one prepared batch must become
// visible together; Abort releases staged resources without changing state.
type Backend interface {
	CurrentRevision() Revision
	Tools(principal Principal) []Tool
	Read(principal Principal, tool string, args json.RawMessage) (any, *Rejection, error)
	Prepare(principal Principal, policy Policy, revision Revision, operations []Operation) (CommitFunc, AbortFunc, *Rejection, error)
}

type grant struct {
	principal Principal
	policy    Policy
}

type idempotentResult struct {
	fingerprint string
	result      Result
}

type writeEnvelope struct {
	Operations       []Operation `json:"operations"`
	ExpectedRevision *Revision   `json:"expected_revision,omitempty"`
}
