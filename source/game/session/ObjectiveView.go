package session

// ObjectiveView is a read-only objective state for HUD and presentation.
type ObjectiveView struct {
	ID          string
	Description string
	Shared      bool
	Completed   bool
}
