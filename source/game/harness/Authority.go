package gameharness

// Authority is the principal-specific write region and ownership budget.
type Authority struct {
	Region *Box   `json:"region,omitempty"`
	Budget Budget `json:"budget,omitempty"`
}
