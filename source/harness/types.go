// Package harness provides a model-neutral, transactional tool boundary for
// observing and changing a running world. It deliberately has no dependency on
// the game simulation, content schemas, renderer, or any model provider.
package harness

import "encoding/json"

// Revision identifies one committed world state. Revisions are monotonic and
// only advance after a mutation has been applied successfully.
type Revision uint64

// PrincipalID identifies the entity on whose behalf a tool is invoked.
type PrincipalID string

// Principal is the security context for a call. Inactive principals cannot
// invoke tools.
type Principal struct {
	ID     PrincipalID `json:"id"`
	Active bool        `json:"active"`
}

// Policy is the authority granted to a principal. Read tools are allowlisted
// explicitly; mutation kinds must be listed explicitly as well. The backend
// enforces world-specific budgets and spatial limits in addition to this
// harness-level policy.
type Policy struct {
	Name            string   `json:"name"`
	ReadOnly        bool     `json:"read_only,omitempty"`
	AllowReadTools  []string `json:"allow_read_tools,omitempty"`
	AllowWriteKinds []string `json:"allow_write_kinds,omitempty"`
	MaxOperations   int      `json:"max_operations,omitempty"`
}

// Tool describes one callable operation. InputSchema is a JSON Schema object
// understood by a model or other client. Write tools all accept
// {"operations":[...],"expected_revision":N}.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Write       bool            `json:"write,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// Operation is one mutation inside a batch. Target is a stable logical handle,
// never a runtime entity or ECS identifier. Payload is validated by the
// backend according to Kind.
type Operation struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	Target  string          `json:"target,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Call is a tool invocation. ExpectedRevision may be supplied in the call or
// inside write arguments; both must agree when both are present.
type Call struct {
	Tool             string          `json:"tool"`
	Args             json.RawMessage `json:"args"`
	ExpectedRevision *Revision       `json:"expected_revision,omitempty"`
	IdempotencyKey   string          `json:"idempotency_key,omitempty"`
}

// Rejection is a stable, machine-readable refusal. Rejections never indicate a
// partial mutation.
type Rejection struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Applied describes one committed root object. Object is the stable handle;
// Kind is the logical operation kind.
type Applied struct {
	OperationID string `json:"operation_id"`
	Object      string `json:"object"`
	Kind        string `json:"kind"`
}

// Receipt is returned by a successful mutation.
type Receipt struct {
	Revision Revision  `json:"revision"`
	Applied  []Applied `json:"applied"`
}

// Result is the stable result of any call.
type Result struct {
	OK         bool       `json:"ok"`
	Revision   Revision   `json:"revision"`
	Tool       string     `json:"tool,omitempty"`
	ReadOnly   bool       `json:"read_only,omitempty"`
	Data       any        `json:"data,omitempty"`
	Receipt    *Receipt   `json:"receipt,omitempty"`
	Rejection  *Rejection `json:"rejection,omitempty"`
	Idempotent bool       `json:"idempotent,omitempty"`
}

// AuditRecord is retained for every invocation, including rejected ones.
type AuditRecord struct {
	Sequence       uint64      `json:"sequence"`
	Principal      PrincipalID `json:"principal"`
	Tool           string      `json:"tool"`
	Write          bool        `json:"write"`
	OK             bool        `json:"ok"`
	Idempotent     bool        `json:"idempotent,omitempty"`
	Code           string      `json:"code,omitempty"`
	RevisionBefore Revision    `json:"revision_before"`
	RevisionAfter  Revision    `json:"revision_after"`
}

// CommitResult is returned by a backend after all operations have landed.
// Revision must be greater than the revision the transaction was prepared at.
type CommitResult struct {
	Revision Revision
	Applied  []Applied
}

// CommitFunc applies a prepared batch. Backends must either apply every
// operation or none. Revision is the backend's current revision at commit.
type CommitFunc func() (CommitResult, error)

// AbortFunc releases any resources reserved while preparing a batch.
type AbortFunc func()
