package scripting

import "gokeen/engine/script"

// Condition is a reusable named script condition backed by a predicate.
type Condition struct {
	ConditionName string
	Predicate     func(ctx script.Context, args script.Args) bool
}

// Name returns the registered condition name.
func (c *Condition) Name() string {
	return c.ConditionName
}

// Test invokes the condition predicate.
func (c *Condition) Test(ctx script.Context, args script.Args) bool {

	if c.Predicate != nil {
		return c.Predicate(ctx, args)
	} else {
		return true
	}

}
