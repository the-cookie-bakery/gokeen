package script

import "fmt"
import "sort"
import "strings"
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
	if action == nil {

		return fmt.Errorf("SCRIPT: nil action")
	}

	name := action.Name()
	if name == "" {

		return fmt.Errorf("SCRIPT: action has empty name")
	}

	e.mutex.Lock()
	defer e.mutex.Unlock()
	if _, exists := e.actions[name]; exists == true {

		return fmt.Errorf("SCRIPT: action %q already registered", name)
	}

	e.actions[name] = action
	return nil
}

// RegisterCondition adds a named condition.
func (e *Engine) RegisterCondition(condition Condition) error {
	if condition == nil {

		return fmt.Errorf("SCRIPT: nil condition")
	}

	name := condition.Name()
	if name == "" {

		return fmt.Errorf("SCRIPT: condition has empty name")
	}

	e.mutex.Lock()
	defer e.mutex.Unlock()
	if _, exists := e.conditions[name]; exists == true {

		return fmt.Errorf("SCRIPT: condition %q already registered", name)
	}

	e.conditions[name] = condition
	return nil
}

// RegisterModule installs a parsed module by ID.
func (e *Engine) RegisterModule(module *Module) error {
	if module == nil || module.ID == "" {

		return fmt.Errorf("SCRIPT: module is nil or has empty id")
	}

	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.modules[module.ID] = module
	return nil
}

// LoadModule parses and registers a JSON module.
func (e *Engine) LoadModule(data []byte) (*Module, error) {
	module, err := ParseModule(data)
	if err != nil {

		return nil, err
	}

	if register_err := e.RegisterModule(module); register_err != nil {

		return nil, register_err
	}

	return module, nil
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

		return fmt.Errorf("SCRIPT: nil engine")
	}

	e.mutex.RLock()
	module, ok := e.modules[module_id]
	if ok == false {

		e.mutex.RUnlock()
		return fmt.Errorf("SCRIPT: module %q not found", module_id)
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
			if has_action == false {

				return fmt.Errorf("SCRIPT: module %q references unknown action %q", module_id, instruction.Action)
			}

			merged := resolveArgs(mergeArgs(event_args, instruction.Args), event_args)
			if err := action.Execute(ctx, merged); err != nil {

				return fmt.Errorf("SCRIPT: module %q action %q: %w", module_id, instruction.Action, err)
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
		}

		if condition.Test(ctx, resolveArgs(mergeArgs(event_args, spec.Args), event_args)) == false {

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

// mergeArgs returns event args overlaid with instruction args.
func mergeArgs(base Args, override Args) Args {
	if base == nil && override == nil {

		return nil
	}

	out := make(Args, len(base)+len(override))
	for key, value := range base {

		out[key] = value
	}

	for key, value := range override {

		out[key] = value
	}

	return out
}

// resolveArgs substitutes typed references like "$x" and inline "${x}"
// placeholders from event arguments.
func resolveArgs(args Args, source Args) Args {
	if args == nil {

		return nil
	}

	for key, value := range args {

		text, is_string := value.(string)
		if is_string == false {

			continue
		}

		if strings.HasPrefix(text, "$") && strings.HasPrefix(text, "${") == false {

			ref := strings.TrimPrefix(text, "$")
			if replacement, ok := source[ref]; ok == true {

				args[key] = replacement
			}

			continue
		}

		if strings.Contains(text, "$") == true {

			refs := make([]string, 0, len(source))
			for ref := range source {

				refs = append(refs, ref)
			}
			sort.Slice(refs, func(i, j int) bool { return len(refs[i]) > len(refs[j]) })
			for _, ref := range refs {

				replacement := fmt.Sprintf("%v", source[ref])
				text = strings.ReplaceAll(text, "${"+ref+"}", replacement)
				text = strings.ReplaceAll(text, "$"+ref, replacement)
			}

			args[key] = text
		}
	}

	return args
}
