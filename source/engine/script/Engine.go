package script

import "fmt"
import "sort"
import "sync"

// Engine is the script runtime registry. It resolves named actions and
// conditions and executes declarative modules deterministically.
type Engine struct {
	mutex      sync.RWMutex
	actions    map[string]Action
	conditions map[string]Condition
	modules    map[string]*Module
}

// NewEngine creates an empty script runtime.
func NewEngine() *Engine {
	return &Engine{
		actions:    make(map[string]Action),
		conditions: make(map[string]Condition),
		modules:    make(map[string]*Module),
	}
}

// RegisterAction adds a named action.
func (e *Engine) RegisterAction(action Action) error {

	if action != nil {

		name := action.Name()
		if name != "" {

			e.mutex.Lock()
			defer e.mutex.Unlock()
			if _, exists := e.actions[name]; exists == false {

				e.actions[name] = action
				return nil

			} else {
				return fmt.Errorf("script.Engine.RegisterAction: SCRIPT: action %q already registered", name)
			}

		} else {
			return fmt.Errorf("script.Engine.RegisterAction: SCRIPT: action has empty name")
		}

	} else {
		return fmt.Errorf("script.Engine.RegisterAction: SCRIPT: nil action")
	}

}

// RegisterCondition adds a named condition.
func (e *Engine) RegisterCondition(condition Condition) error {

	if condition != nil {

		name := condition.Name()
		if name != "" {

			e.mutex.Lock()
			defer e.mutex.Unlock()
			if _, exists := e.conditions[name]; exists == false {

				e.conditions[name] = condition
				return nil

			} else {
				return fmt.Errorf("script.Engine.RegisterCondition: SCRIPT: condition %q already registered", name)
			}

		} else {
			return fmt.Errorf("script.Engine.RegisterCondition: SCRIPT: condition has empty name")
		}

	} else {
		return fmt.Errorf("script.Engine.RegisterCondition: SCRIPT: nil condition")
	}

}

// RegisterModule installs a parsed module by ID.
func (e *Engine) RegisterModule(module *Module) error {

	if (module == nil || module.ID == "") == false {

		e.mutex.Lock()
		defer e.mutex.Unlock()
		e.modules[module.ID] = module
		return nil

	} else {
		return fmt.Errorf("script.Engine.RegisterModule: SCRIPT: module is nil or has empty id")
	}

}

// LoadModule parses and registers a JSON module.
func (e *Engine) LoadModule(data []byte) (*Module, error) {

	module, err := ParseModule(data)
	if err == nil {
		if register_err := e.RegisterModule(module); register_err == nil {
			return module, nil
		} else {
			return nil, register_err
		}
	} else {
		return nil, err
	}

}

// Module returns a registered script module.
func (e *Engine) Module(module_id string) (*Module, bool) {

	e.mutex.RLock()
	defer e.mutex.RUnlock()
	module, ok := e.modules[module_id]
	return module, ok

}

// Run executes all rules of module_id matching event.
func (e *Engine) Run(ctx Context, module_id string, event string, event_args Args) error {

	if e == nil {

		return fmt.Errorf("script.Engine.Run: SCRIPT: nil engine")
	}

	e.mutex.RLock()
	module, ok := e.modules[module_id]
	if ok == false {

		e.mutex.RUnlock()
		return fmt.Errorf("script.Engine.Run: SCRIPT: module %q not found", module_id)

	}

	rules := append([]Rule(nil), module.Rules...)
	actions := make(map[string]Action, len(e.actions))
	for name, action := range e.actions {

		actions[name] = action
	}

	conditions := make(map[string]Condition, len(e.conditions))
	for name, condition := range e.conditions {

		conditions[name] = condition
	}

	e.mutex.RUnlock()
	for _, rule := range rules {

		if rule.Event != event {

			continue
		}

		if e.checkConditions(ctx, rule.Conditions, conditions, event_args) == false {

			continue
		}

		for _, instruction := range rule.Actions {

			action, has_action := actions[instruction.Action]
			if has_action == true {

				merged := resolveArgs(mergeArgs(event_args, instruction.Args), event_args)
				if err := action.Execute(ctx, merged); err != nil {

					return fmt.Errorf("script.Engine.Run: SCRIPT: module %q action %q: %w", module_id, instruction.Action, err)
				}

			} else {
				return fmt.Errorf("script.Engine.Run: SCRIPT: module %q references unknown action %q", module_id, instruction.Action)
			}

		}

	}

	return nil

}

// checkConditions evaluates a rule's conditions in order.
func (e *Engine) checkConditions(ctx Context, specs []ConditionSpec, conditions map[string]Condition, event_args Args) bool {

	for _, spec := range specs {

		condition, ok := conditions[spec.Name]
		if ok == false {
			return false
		} else if condition.Test(ctx, resolveArgs(mergeArgs(event_args, spec.Args), event_args)) == false {
			return false
		}

	}

	return true

}

// ConditionNames returns registered condition names in sorted order.
func (e *Engine) ConditionNames() []string {

	e.mutex.RLock()
	defer e.mutex.RUnlock()
	names := make([]string, 0, len(e.conditions))
	for name := range e.conditions {

		names = append(names, name)
	}
	sort.Strings(names)
	return names

}

// ActionNames returns registered action names in sorted order.
func (e *Engine) ActionNames() []string {

	e.mutex.RLock()
	defer e.mutex.RUnlock()
	names := make([]string, 0, len(e.actions))
	for name := range e.actions {

		names = append(names, name)
	}

	sort.Strings(names)
	return names

}

// Validate checks a module's events, conditions, and actions against the
// registered runtime registries.
func (e *Engine) Validate(module *Module) []Diagnostic {

	var out []Diagnostic
	if module != nil {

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

	} else {
		return []Diagnostic{{Message: "module is nil"}}
	}

}
