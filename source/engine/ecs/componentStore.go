package ecs

// componentStore is the type-erased surface used by World to clean up and
// inspect typed component stores.
type componentStore interface {
	componentType() string

	delete(id EntityID)

	has(id EntityID) bool

	count() int

	ids() []EntityID
}
