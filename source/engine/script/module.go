package script

import "encoding/json"
import "fmt"

// ConditionSpec references a registered condition and its arguments.
type ConditionSpec struct {
	Name string `json:"name"`
	Args Args   `json:"args,omitempty"`
}

// Instruction references a registered action and its arguments.
type Instruction struct {
	Action string `json:"action"`
	Args   Args   `json:"args,omitempty"`
}

// Rule runs its actions when Event matches and all conditions pass.
type Rule struct {
	Event      string          `json:"event"`
	Conditions []ConditionSpec `json:"conditions,omitempty"`
	Actions    []Instruction   `json:"actions"`
}

// Module is one script module attached to entities or level events.
type Module struct {
	ID    string `json:"id"`
	Rules []Rule `json:"rules"`
}

// ParseModule decodes and validates a JSON script module.
func ParseModule(data []byte) (*Module, error) {
	var module Module
	if err := json.Unmarshal(data, &module); err != nil {

		return nil, fmt.Errorf("SCRIPT: decode module: %w", err)
	}

	if module.ID == "" {

		return nil, fmt.Errorf("SCRIPT: module id is empty")
	}

	for i, rule := range module.Rules {
		if rule.Event == "" {

			return nil, fmt.Errorf("SCRIPT: module %q rule %d has empty event", module.ID, i)
		}

		for j, instruction := range rule.Actions {
			if instruction.Action == "" {

				return nil, fmt.Errorf("SCRIPT: module %q rule %d action %d has empty action", module.ID, i, j)
			}
		}
	}

	return &module, nil
}
