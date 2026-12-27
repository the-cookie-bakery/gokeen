package script

// Rule runs its actions when Event matches and all conditions pass.
type Rule struct {
	Event      string          `json:"event"`
	Conditions []ConditionSpec `json:"conditions,omitempty"`
	Actions    []Instruction   `json:"actions"`
}
