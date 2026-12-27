package ecs

// System is one fixed-step simulation system. Systems run in ascending Order
// and are expected to be deterministic for a given world state and dt.
type System interface {
	Name() string

	Order() int

	Step(world *World, dt float32) error
}
