package modes

import "gokeen/levels"
import "fmt"

// Registry stores mode descriptors by ID.
type Registry struct {
	descriptors map[levels.Mode]Descriptor
}

// NewRegistry creates an empty mode registry.
func NewRegistry() *Registry {
	return &Registry{descriptors: make(map[levels.Mode]Descriptor)}
}

// Register adds a mode descriptor.
func (r *Registry) Register(descriptor Descriptor) error {

	if descriptor.ID == "" || levels.ValidMode(descriptor.ID) == false {

		return fmt.Errorf("modes.Register: Invalid mode id %q", descriptor.ID)
	} else if _, exists := r.descriptors[descriptor.ID]; exists == true {

		return fmt.Errorf("modes.Register: Mode %q already registered", descriptor.ID)
	}

	r.descriptors[descriptor.ID] = descriptor
	return nil

}

// Get returns a mode descriptor.
func (r *Registry) Get(mode levels.Mode) (Descriptor, bool) {

	if r == nil {

		return Descriptor{}, false
	}

	descriptor, ok := r.descriptors[mode]
	return descriptor, ok

}

// Resolve returns a descriptor or the arena fallback.
func (r *Registry) Resolve(mode levels.Mode) Descriptor {

	if descriptor, ok := r.Get(mode); ok == true {

		return descriptor
	} else if descriptor, ok := r.Get(levels.ModeArena); ok == true {

		return descriptor
	}

	return Descriptor{
		ID:                 levels.ModeArena,
		DisplayName:        "Arena",
		MinPlayers:         1,
		SupportsViewToggle: true,
		AllowsAlienSpawns:  true,
		DefaultView:        levels.ViewFirstPerson,
	}

}
