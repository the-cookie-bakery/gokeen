package scripting

import "gokeen/engine/script"

// ValidateModuleJSON parses and validates one module JSON document against
// the built-in action and condition registries.
func ValidateModuleJSON(data []byte) (*script.Module, []script.Diagnostic) {
	module, err := script.ParseModule(data)
	if err != nil {

		return nil, []script.Diagnostic{{Message: err.Error()}}
	}

	engine := script.NewEngine()
	_ = NewBuiltins().Register(engine)
	return module, engine.Validate(module)
}

// ActionNames returns registered built-in action names sorted alphabetically.
func ActionNames() []string {
	engine := script.NewEngine()
	_ = NewBuiltins().Register(engine)
	return engine.ActionNames()
}

// ConditionNames returns registered built-in condition names sorted.
func ConditionNames() []string {
	engine := script.NewEngine()
	_ = NewBuiltins().Register(engine)
	return engine.ConditionNames()
}
