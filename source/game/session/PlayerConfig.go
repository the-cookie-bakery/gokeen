package session

// PlayerConfig describes one human-controlled slot. Slots are zero-based and
// stable for the lifetime of a session. The simulation never assumes there
// are only one or two slots.
type PlayerConfig struct {
	Name string
	Team Team
}
