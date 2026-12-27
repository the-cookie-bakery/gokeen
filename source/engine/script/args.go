package script

import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"

// Args is a loosely typed argument map passed between script rules, actions,
// and bindings. Values should be JSON-serializable primitives where possible.
type Args map[string]any

// String returns a string argument or the supplied fallback.
func (a Args) String(key, fallback string) string {
	if a == nil {

		return fallback
	}

	value, ok := a[key]
	if ok == false {

		return fallback
	}

	text, is_text := value.(string)
	if is_text == false {

		return fallback
	}

	return text
}

// Float returns a numeric argument converted to float32.
func (a Args) Float(key string, fallback float32) float32 {
	if a == nil {

		return fallback
	}

	value, ok := a[key]
	if ok == false {

		return fallback
	}

	switch number := value.(type) {
	case float32:
		return number
	case float64:
		return float32(number)
	case int:
		return float32(number)
	case int64:
		return float32(number)
	case uint64:
		return float32(number)
	default:
		return fallback
	}
}

// Int returns an integer argument.
func (a Args) Int(key string, fallback int) int {
	if a == nil {

		return fallback
	}

	value, ok := a[key]
	if ok == false {

		return fallback
	}

	switch number := value.(type) {
	case int:
		return number
	case int64:
		return int(number)
	case uint64:
		return int(number)
	case float32:
		return int(number)
	case float64:
		return int(number)
	default:
		return fallback
	}
}

// Bool returns a boolean argument.
func (a Args) Bool(key string, fallback bool) bool {
	if a == nil {

		return fallback
	}

	value, ok := a[key]
	if ok == false {

		return fallback
	}

	flag, is_bool := value.(bool)
	if is_bool == false {

		return fallback
	}

	return flag
}

// Entity resolves an entity handle stored in args under key.
func (a Args) Entity(key string) (ecs.EntityID, bool) {
	if a == nil {

		return 0, false
	}

	value, ok := a[key]
	if ok == false {

		return 0, false
	}

	switch id := value.(type) {
	case ecs.EntityID:
		return id, id.Valid()
	case uint64:
		entity_id := ecs.EntityID(id)
		return entity_id, entity_id.Valid()
	default:
		return 0, false
	}
}

// Vec3 reads a three-component vector from an array or vector value.
func (a Args) Vec3(key string, fallback maths.Vec3) maths.Vec3 {
	if a == nil {

		return fallback
	}

	value, ok := a[key]
	if ok == false {

		return fallback
	}

	switch vector := value.(type) {
	case maths.Vec3:
		return vector
	case [3]float32:
		return maths.V3(vector[0], vector[1], vector[2])
	case []float32:
		if len(vector) >= 3 {

			return maths.V3(vector[0], vector[1], vector[2])
		}
	case []any:
		if len(vector) >= 3 {

			return maths.V3(asFloat32(vector[0]), asFloat32(vector[1]), asFloat32(vector[2]))
		}
	case map[string]any:
		return maths.V3(asFloat32(vector["x"]), asFloat32(vector["y"]), asFloat32(vector["z"]))
	}
	return fallback
}

// List returns a slice argument as []any.
func (a Args) List(key string) []any {
	if a == nil {

		return nil
	}

	value, ok := a[key]
	if ok == false {

		return nil
	}

	list, is_list := value.([]any)
	if is_list == true {

		return list
	}

	return nil
}

// LookupPath resolves a dotted key path through nested argument maps.
func (a Args) LookupPath(path string) (any, bool) {
	if a == nil || path == "" {

		return nil, false
	}

	parts := splitPath(path)
	var current any = map[string]any(a)
	for _, part := range parts {
		object, ok := current.(map[string]any)
		if ok == false {

			if args_map, is_args := current.(Args); is_args == true {

				object = map[string]any(args_map)
			} else {

				return nil, false
			}
		}

		next, found := object[part]
		if found == false {

			return nil, false
		}

		current = next
	}
	return current, true
}

func splitPath(path string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '.' {

			if i > start {

				parts = append(parts, path[start:i])
			}
			start = i + 1
		}
	}
	if start < len(path) {

		parts = append(parts, path[start:])
	}
	return parts
}

func asFloat32(value any) float32 {
	switch number := value.(type) {
	case float32:
		return number
	case float64:
		return float32(number)
	case int:
		return float32(number)
	case int64:
		return float32(number)
	case uint64:
		return float32(number)
	default:
		return 0
	}
}
