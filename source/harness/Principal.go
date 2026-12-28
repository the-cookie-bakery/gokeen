package harness

// Principal is the security context for a call. Inactive principals cannot
// invoke tools.
type Principal struct {
	ID     PrincipalID `json:"id"`
	Active bool        `json:"active"`
}
