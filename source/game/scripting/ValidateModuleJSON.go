package scripting

import "gokeen/engine/script"

// ValidateModuleJSON parses and validates one module JSON document against
// the built-in action and condition registries.
func ValidateModuleJSON(data []byte) (*script.Module, []script.Diagnostic) {

	module, err := script.ParseModule(data)
	if err == nil {

		engine := script.NewEngine()
		_ = NewBuiltins().Register(engine)
		return module, engine.Validate(module)

	} else {
		return nil, []script.Diagnostic{{Message: err.Error()}}
	}

}
