package script

// ConditionSpec references a registered condition and its arguments.
type ConditionSpec struct {
	Name string `json:"name"`
	Args Args   `json:"args,omitempty"`
}
