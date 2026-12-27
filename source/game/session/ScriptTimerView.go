package session

type ScriptTimerView struct {
	Entity    string
	ID        string
	Event     string
	Remaining float32
	Repeat    float32
	ArgsJSON  []byte
}
