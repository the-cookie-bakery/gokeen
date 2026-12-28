package harness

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
