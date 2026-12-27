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

	if (w == nil || w.resources == nil) == false {

		key := reflect.TypeOf((*T)(nil)).Elem()
		value, ok := w.resources[key]
		if ok == true {

			typed, typed_ok := value.(T)
			if typed_ok == true {
				return &typed, true
			} else {
				return nil, false
			}

		} else {
			return nil, false
		}

	} else {
		return nil, false
	}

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
	return fmt.Errorf("ecs.World.ExplainMissingResource: ECS: missing resource %T", *new(T))
}

// World owns entities and their typed component stores. Entity creation,
// lookup, and destruction are deterministic and support deferred mutation via
// a CommandQueue.
type World struct {
	generations []uint32
	alive       []bool
	free        []uint32
	nextIndex   uint32
	stores      map[reflect.Type]componentStore
	resources   map[reflect.Type]any
	order       []EntityID
}

// NewWorld creates an empty ECS world.
func NewWorld() *World {
	return &World{stores: make(map[reflect.Type]componentStore), resources: make(map[reflect.Type]any)}
}

// Create allocates a new live entity handle. Freed slots are reused with an
// incremented generation.
func (w *World) Create() EntityID {

	if n := len(w.free); n > 0 {

		index := w.free[n-1]
		w.free = w.free[:n-1]
		w.alive[index] = true
		w.generations[index]++
		if w.generations[index] == 0 {

			w.generations[index] = 1
		}

		id := makeEntityID(index, w.generations[index])
		w.order = append(w.order, id)
		return id

	}

	index := w.nextIndex
	w.nextIndex++
	w.generations = append(w.generations, 1)
	w.alive = append(w.alive, true)
	id := makeEntityID(index, 1)
	w.order = append(w.order, id)
	return id

}

// Alive reports whether the handle refers to a live entity of the current
// generation.
func (w *World) Alive(id EntityID) bool {

	if id.Valid() == true {

		index := id.Index()
		if (int(index) >= len(w.alive) || w.alive[index] == false) == false {
			return w.generations[index] == id.Generation()
		} else {
			return false
		}

	} else {
		return false
	}

}

// Destroy removes an entity and all of its components.
func (w *World) Destroy(id EntityID) {

	if w.Alive(id) == false {

		return
	}

	for _, store := range w.stores {
		store.delete(id)
	}

	index := id.Index()
	w.alive[index] = false
	w.free = append(w.free, index)
	w.removeOrder(id)

}

// removeOrder drops id from the deterministic entity list.
func (w *World) removeOrder(id EntityID) {
	for i, candidate := range w.order {
		if candidate == id {

			w.order = append(w.order[:i], w.order[i+1:]...)
			break

		}
	}
}

// Store returns the typed component store for T, creating it on demand.
func (w *World) Store[T any]() *Store[T] {

	key := reflect.TypeOf((*T)(nil)).Elem()
	if store, ok := w.stores[key]; ok == false {

		store := NewStore[T]()
		w.stores[key] = store
		return store

	} else {
		return store.(*Store[T])
	}

}

// Set writes a component on a live entity.
func (w *World) Set[T any](id EntityID, value T) error {

	if w.Alive(id) == true {

		w.Store[T]().Set(id, value)
		return nil

	} else {
		return fmt.Errorf("ecs.World.Set: ECS: set component on dead entity %s", id)
	}

}

// Get reads a component from a live entity.
func (w *World) Get[T any](id EntityID) (*T, bool) {

	if w.Alive(id) == true {
		return w.Store[T]().Get(id)
	} else {
		return nil, false
	}

}

// Remove drops one component from an entity.
func (w *World) Remove[T any](id EntityID) {
	w.Store[T]().Delete(id)
}

// Has reports whether a live entity owns component T.
func (w *World) Has[T any](id EntityID) bool {

	if w.Alive(id) == true {
		return w.Store[T]().has(id)
	} else {
		return false
	}

}

// Count returns the number of live entities.
func (w *World) Count() int {

	n := 0
	for _, alive := range w.alive {
		if alive == true {

			n++
		}
	}

	return n

}

// Entities returns live entity handles in deterministic order.
func (w *World) Entities() []EntityID {

	out := make([]EntityID, 0, w.Count())
	for _, id := range w.order {
		if w.Alive(id) == true {

			out = append(out, id)
		}
	}

	return out

}
