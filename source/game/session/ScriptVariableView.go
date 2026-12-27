package session

// Snapshot is a plain copy of the session state. It is not yet the wire
// format, but it gives rendering and tests a stable read-only view.
type ScriptVariableView struct {
	Entity string
	Name   string
	Value  float32
}
