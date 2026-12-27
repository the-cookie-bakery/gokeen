package ecs

// Command is one deferred world mutation. Applying commands at a defined
// boundary lets systems and scripts mutate entities without invalidating
// iteration in progress.
type Command interface {
	Apply(world *World)
}
