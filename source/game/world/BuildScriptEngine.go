package world

import "gokeen/engine/script"
import "gokeen/game/scripting"
import "gokeen/levels"
import "fmt"
import "strings"

// BuildScriptEngine compiles and validates all embedded script modules for a
// level.
func BuildScriptEngine(level *levels.Level) (*script.Engine, error) {

	engine := script.NewEngine()
	if err := scripting.NewBuiltins().Register(engine); err == nil {
		if level == nil {
			return engine, nil
		} else {

			for _, spec := range level.Scripts {

				module, err := script.ParseModule(spec.Module)
				if err == nil {
					if spec.ID != "" && module.ID != spec.ID {
						return nil, fmt.Errorf("world.BuildScriptEngine: WORLD: script %q module id is %q", spec.ID, module.ID)
					} else {

						diagnostics := engine.Validate(module)
						if len(diagnostics) > 0 {

							messages := make([]string, 0, len(diagnostics))
							for _, diagnostic := range diagnostics {

								messages = append(messages, diagnostic.String())
							}
							return nil, fmt.Errorf("world.BuildScriptEngine: WORLD: script %q invalid: %s", spec.ID, strings.Join(messages, "; "))

						}

						if err := engine.RegisterModule(module); err != nil {

							return nil, err
						}

					}
				} else {
					return nil, fmt.Errorf("world.BuildScriptEngine: WORLD: script %q: %w", spec.ID, err)
				}

			}
			return engine, nil

		}
	} else {
		return nil, err
	}

}
