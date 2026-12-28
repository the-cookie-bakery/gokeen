package harness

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
