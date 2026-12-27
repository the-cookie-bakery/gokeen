package editor

// PlaytestEvent reports a control transition from a live playtest session.
type PlaytestEvent struct {
	ToggleEdit bool
	Stop       bool
	Message    string
}
