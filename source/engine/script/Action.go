package script

// Action is a named command callable from a script instruction.
type Action interface {
	Name() string

	Execute(ctx Context, args Args) error
}
