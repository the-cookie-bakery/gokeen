package script

// Condition is a named predicate evaluated before a script rule runs.
type Condition interface {
	Name() string

	Test(ctx Context, args Args) bool
}
