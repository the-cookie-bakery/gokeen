package ecs

import "reflect"

// Store holds one component type keyed by EntityID. Component pointers remain
// valid until the component is removed or the owning entity is destroyed.
type Store[T any] struct {
	values map[EntityID]*T
	order  []EntityID
}

// NewStore allocates an empty typed component store.
func NewStore[T any]() *Store[T] {
	return &Store[T]{values: make(map[EntityID]*T)}
}

// Set inserts or overwrites a component value for id.
func (s *Store[T]) Set(id EntityID, value T) {

	if s.values == nil {

		s.values = make(map[EntityID]*T)
	}

	if existing, ok := s.values[id]; ok == true {

		*existing = value
		return

	}

	v := new(T)
	*v = value
	s.values[id] = v
	s.order = append(s.order, id)

}

// Get returns the stored component pointer.
func (s *Store[T]) Get(id EntityID) (*T, bool) {

	if s == nil {

		return nil, false
	}

	v, ok := s.values[id]
	return v, ok

}

// Delete removes the component for id.
func (s *Store[T]) Delete(id EntityID) {
	s.delete(id)
}

// delete removes the component and keeps the iteration order compact.
func (s *Store[T]) delete(id EntityID) {

	if s == nil {

		return
	}

	if _, ok := s.values[id]; ok == false {

		return
	}

	delete(s.values, id)
	for i, candidate := range s.order {
		if candidate == id {

			s.order[i] = s.order[len(s.order)-1]
			s.order = s.order[:len(s.order)-1]
			break

		}
	}

}

// has reports whether id has this component.
func (s *Store[T]) has(id EntityID) bool {

	if s == nil {

		return false
	}

	_, ok := s.values[id]
	return ok

}

// Len returns the number of stored components.
func (s *Store[T]) Len() int {

	if s == nil {

		return 0
	}

	return len(s.values)

}

// count satisfies componentStore.
func (s *Store[T]) count() int {
	return s.Len()
}

// IDs returns a copy of the deterministic component order.
func (s *Store[T]) IDs() []EntityID {

	if s == nil {

		return nil
	}

	return append([]EntityID(nil), s.order...)

}

// ids satisfies componentStore.
func (s *Store[T]) ids() []EntityID {
	return s.IDs()
}

// Each iterates components in deterministic insertion order.
func (s *Store[T]) Each(fn func(EntityID, *T)) {

	if s == nil {

		return
	}

	for _, id := range s.order {

		v, ok := s.values[id]
		if ok == true {

			fn(id, v)
		}

	}

}

// Values returns all component pointers in deterministic order.
func (s *Store[T]) Values() []*T {

	if s == nil {

		return nil
	}

	out := make([]*T, 0, len(s.order))
	for _, id := range s.order {
		if v, ok := s.values[id]; ok == true {

			out = append(out, v)
		}
	}

	return out

}

// componentType returns the Go type name of the stored component.
func (s *Store[T]) componentType() string {
	return reflect.TypeOf((*T)(nil)).Elem().String()
}
