package script

import "encoding/json"
import "fmt"

// Module is one script module attached to entities or level events.
type Module struct {
	ID    string `json:"id"`
	Rules []Rule `json:"rules"`
}

// ParseModule decodes and validates a JSON script module.
func ParseModule(data []byte) (*Module, error) {

	var module Module
	if err := json.Unmarshal(data, &module); err == nil {
		if module.ID == "" {
			return nil, fmt.Errorf("script.ParseModule: SCRIPT: module id is empty")
		} else {

			for i, rule := range module.Rules {

				if rule.Event != "" {
					for j, instruction := range rule.Actions {
						if instruction.Action == "" {

							return nil, fmt.Errorf("script.ParseModule: SCRIPT: module %q rule %d action %d has empty action", module.ID, i, j)
						}
					}
				} else {
					return nil, fmt.Errorf("script.ParseModule: SCRIPT: module %q rule %d has empty event", module.ID, i)
				}

			}

			return &module, nil

		}
	} else {
		return nil, fmt.Errorf("script.ParseModule: SCRIPT: decode module: %w", err)
	}

}
