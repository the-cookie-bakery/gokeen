package harness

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
