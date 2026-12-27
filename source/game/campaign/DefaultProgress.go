package campaign

// DefaultProgress returns a fresh campaign start state.
func DefaultProgress() Progress {
	return Progress{Health: 100, Ammo: 50, Lives: 3}
}
