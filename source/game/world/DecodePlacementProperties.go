package world

import "gokeen/levels"
import "fmt"

// DecodePlacementProperties decodes entity properties from the shared level
// registry so editor, runtime, and validation agree on schemas.
func DecodePlacementProperties(level_type string, properties []byte) (any, error) {

	registry := levels.BuiltinRegistry()
	if registry.Has(level_type) == true {
		return registry.Decode(level_type, properties)
	} else {
		return nil, fmt.Errorf("world.DecodePlacementProperties: WORLD: unknown level entity type %q", level_type)
	}

}
