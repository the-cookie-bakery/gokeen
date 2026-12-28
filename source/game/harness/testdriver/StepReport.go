package testdriver

import "gokeen/harness"

// StepReport pairs the chosen intent with the unchanged harness result.
type StepReport struct {
	Kind   StepKind
	Result harness.Result
}
