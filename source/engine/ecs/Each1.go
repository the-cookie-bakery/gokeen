package ecs

// Each1 iterates every entity owning component T.
func Each1[T any](w *World, fn func(EntityID, *T)) {
	w.Store[T]().Each(fn)
}
