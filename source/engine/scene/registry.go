package scene

import "fmt"

// Registry maps prefab type names to prefab factories.
type Registry struct {
	prefabs map[string]Prefab
}

// NewRegistry creates an empty prefab registry.
func NewRegistry() *Registry {
	return &Registry{prefabs: make(map[string]Prefab)}
}

// Register adds a prefab definition.
func (r *Registry) Register(prefab Prefab) error {
	if prefab == nil {

		return fmt.Errorf("SCENE: nil prefab")
	}

	type_name := prefab.Type()
	if type_name == "" {

		return fmt.Errorf("SCENE: prefab has empty type")
	}

	if _, exists := r.prefabs[type_name]; exists == true {

		return fmt.Errorf("SCENE: prefab %q already registered", type_name)
	}

	r.prefabs[type_name] = prefab
	return nil
}

// Prefab returns the registered prefab for a type.
func (r *Registry) Prefab(type_name string) (Prefab, bool) {
	if r == nil {

		return nil, false
	}

	prefab, ok := r.prefabs[type_name]
	return prefab, ok
}

// Has reports whether a prefab type is registered.
func (r *Registry) Has(type_name string) bool {
	_, ok := r.Prefab(type_name)
	return ok
}

// Types returns registered prefab type names in insertion order of first
// registration; callers needing sorted output should sort the result.
func (r *Registry) Types() []string {
	if r == nil {

		return nil
	}

	out := make([]string, 0, len(r.prefabs))
	for type_name := range r.prefabs {

		out = append(out, type_name)
	}

	return out
}
