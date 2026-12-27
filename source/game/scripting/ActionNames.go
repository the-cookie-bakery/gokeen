package scripting

import "gokeen/engine/script"

// ActionNames returns registered built-in action names sorted alphabetically.
func ActionNames() []string {

	engine := script.NewEngine()
	_ = NewBuiltins().Register(engine)
	return engine.ActionNames()

}
