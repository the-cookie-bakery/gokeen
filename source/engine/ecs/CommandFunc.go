package ecs

// CommandFunc adapts a function into a deferred Command.
type CommandFunc func(world *World)

// Apply executes the wrapped mutation.
func (fn CommandFunc) Apply(world *World) {

	if fn == nil {

		return
	}

	fn(world)

}
