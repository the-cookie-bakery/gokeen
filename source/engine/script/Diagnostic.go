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
