package script

// Emitted is an event emitted by a script action during execution.
type Emitted struct {
	Event string
	Args  Args
}
