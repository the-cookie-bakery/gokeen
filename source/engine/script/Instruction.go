package script

// Instruction references a registered action and its arguments.
type Instruction struct {
	Action string `json:"action"`
	Args   Args   `json:"args,omitempty"`
}
