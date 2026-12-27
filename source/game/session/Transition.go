package session

// Transition describes a pending level change triggered by a door.
type Transition struct {
	Level  string
	Spawn  string
	Return string
	Done   bool
}
