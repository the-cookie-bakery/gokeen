package scripting

import "gokeen/engine/script"

// ConditionNames returns registered built-in condition names sorted.
func ConditionNames() []string {

	engine := script.NewEngine()
	_ = NewBuiltins().Register(engine)
	return engine.ConditionNames()

}
