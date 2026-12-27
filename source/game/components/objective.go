package components

// Objective is a shared or per-player gameplay objective component.
type Objective struct {
	ID          string
	Description string
	Shared      bool
	Completed   bool
}
