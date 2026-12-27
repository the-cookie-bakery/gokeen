package ecs

import "fmt"
import "reflect"

// SetResource installs one singleton world resource of type T.
func (w *World) SetResource[T any](value T) {
	if w.resources == nil {

		w.resources = make(map[reflect.Type]any)
	}

	key := reflect.TypeOf((*T)(nil)).Elem()
	w.resources[key] = value
}

// Resource returns the singleton resource of type T.
func (w *World) Resource[T any]() (*T, bool) {
	if w == nil || w.resources == nil {

		return nil, false
	}

	key := reflect.TypeOf((*T)(nil)).Elem()
	value, ok := w.resources[key]
	if ok == false {

		return nil, false
	}

	typed, typed_ok := value.(T)
	if typed_ok == false {

		return nil, false
	}

	return &typed, true
}

// HasResource reports whether a resource of type T exists.
func (w *World) HasResource[T any]() bool {
	_, ok := w.Resource[T]()
	return ok
}

// RemoveResource deletes a world resource.
func (w *World) RemoveResource[T any]() {
	if w == nil || w.resources == nil {

		return
	}

	key := reflect.TypeOf((*T)(nil)).Elem()
	delete(w.resources, key)
}

// Ensure World resource mutation errors are reported consistently by callers.
func (w *World) ExplainMissingResource[T any]() error {
	return fmt.Errorf("ECS: missing resource %T", *new(T))
}
