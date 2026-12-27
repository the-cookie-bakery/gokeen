package script

import "fmt"

// Diagnostic describes one validation issue in a script module.
type Diagnostic struct {
	Module    string
	Event     string
	RuleIndex int
	Action    string
	Condition string
	Message   string
}

// String formats a diagnostic with its script source location.
func (d Diagnostic) String() string {
	location := fmt.Sprintf("module %q rule %d", d.Module, d.RuleIndex)
	if d.Event != "" {

		location += " event " + d.Event
	}

	if d.Action != "" {

		location += " action " + d.Action
	}

	if d.Condition != "" {

		location += " condition " + d.Condition
	}

	return location + ": " + d.Message
}

// Validate checks a module's events, conditions, and actions against the
// registered runtime registries.
func (e *Engine) Validate(module *Module) []Diagnostic {
	var out []Diagnostic
	if module == nil {

		return []Diagnostic{{Message: "module is nil"}}
	}

	if module.ID == "" {

		out = append(out, Diagnostic{Message: "module id is empty"})
	}

	e.mutex.RLock()
	defer e.mutex.RUnlock()
	for i, rule := range module.Rules {
		if rule.Event == "" {

			out = append(out, Diagnostic{Module: module.ID, RuleIndex: i, Message: "event is empty"})
		}

		for _, condition := range rule.Conditions {
			if condition.Name == "" {

				out = append(out, Diagnostic{Module: module.ID, Event: rule.Event, RuleIndex: i, Message: "condition name is empty"})
				continue
			}

			if _, ok := e.conditions[condition.Name]; ok == false {

				out = append(out, Diagnostic{
					Module: module.ID, Event: rule.Event, RuleIndex: i,
					Condition: condition.Name, Message: "unknown condition",
				})
			}
		}

		for j, instruction := range rule.Actions {
			if instruction.Action == "" {

				out = append(out, Diagnostic{
					Module: module.ID, Event: rule.Event, RuleIndex: i,
					Action: fmt.Sprintf("#%d", j), Message: "action name is empty",
				})
				continue
			}

			if _, ok := e.actions[instruction.Action]; ok == false {

				out = append(out, Diagnostic{
					Module: module.ID, Event: rule.Event, RuleIndex: i,
					Action: instruction.Action, Message: "unknown action",
				})
			}
		}
	}
	return out
}
