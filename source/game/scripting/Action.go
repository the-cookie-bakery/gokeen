package scripting

import "gokeen/engine/script"

// Action is a reusable named script action backed by a handler function.
type Action struct {
	ActionName string
	Handler    func(ctx script.Context, args script.Args) error
}

// Name returns the registered action name.
func (a *Action) Name() string {
	return a.ActionName
}

// Execute invokes the action handler.
func (a *Action) Execute(ctx script.Context, args script.Args) error {

	if a.Handler != nil {
		return a.Handler(ctx, args)
	} else {
		return nil
	}

}
