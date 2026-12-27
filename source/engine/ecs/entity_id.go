package ecs

import "fmt"

// EntityID is a generational entity handle. The upper 32 bits hold the
// entity index and the lower 32 bits hold its generation. The zero value is
// invalid and never refers to a live entity.
type EntityID uint64

// makeEntityID encodes an index and generation into an EntityID.
func makeEntityID(index, generation uint32) EntityID {
	return EntityID(uint64(index)<<32 | uint64(generation))
}

// Index returns the slot index of the entity.
func (id EntityID) Index() uint32 {
	return uint32(uint64(id) >> 32)
}

// Generation returns the generation counter of the entity.
func (id EntityID) Generation() uint32 {
	return uint32(id)
}

// Valid reports whether the handle can address a live entity.
func (id EntityID) Valid() bool {
	return id != 0
}

// String renders a human-readable entity handle.
func (id EntityID) String() string {
	if id.Valid() == false {
		return "EntityID(invalid)"
	}

	return fmt.Sprintf("EntityID(%d:%d)", id.Index(), id.Generation())
}
