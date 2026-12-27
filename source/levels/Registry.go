package levels

import "encoding/json"
import "fmt"

type Registry struct {
	defs map[string]EntityDefinition
}

func NewRegistry() *Registry {
	return &Registry{defs: make(map[string]EntityDefinition)}
}

func (r *Registry) Register(def EntityDefinition) error {

	if def.Type == "" {
		return fmt.Errorf("levels.Registry.Register: Entity definition has empty type")
	} else if _, ok := r.defs[def.Type]; ok == true {
		return fmt.Errorf("levels.Registry.Register: Entity type %q already registered", def.Type)
	} else {

		if def.Decode == nil {
			def.Decode = func(json.RawMessage) (any, error) { return struct{}{}, nil }
		}
		if def.DisplayName == "" {
			def.DisplayName = def.Type
		}
		r.defs[def.Type] = def
		return nil

	}

}

func (r *Registry) Has(type_name string) bool {

	if r == nil {
		return false
	}
	_, ok := r.defs[type_name]
	return ok

}

func (r *Registry) Definition(type_name string) (EntityDefinition, bool) {

	if r == nil {
		return EntityDefinition{}, false
	}
	def, ok := r.defs[type_name]
	return def, ok

}

func (r *Registry) Decode(type_name string, raw json.RawMessage) (any, error) {

	def, ok := r.Definition(type_name)
	if ok == true {
		return def.Decode(raw)
	} else {
		return nil, fmt.Errorf("levels.Registry.Decode: Unknown entity type %q", type_name)
	}

}

func (r *Registry) Types() []EntityDefinition {

	if r == nil {
		return nil
	}
	out := make([]EntityDefinition, 0, len(r.defs))
	for _, def := range r.defs {
		out = append(out, def)
	}
	return out

}
