package world

import "gokeen/engine/scene"
import "gokeen/levels"

// NewPrefabRegistry constructs the built-in prefab catalog shared by runtime
// world building and editor previews.
func NewPrefabRegistry() *scene.Registry {

	registry := scene.NewRegistry()
	for _, definition := range levels.BuiltinRegistry().Types() {

		_ = registry.Register(&LevelPrefab{Kind: definition.Type})
	}

	_ = registry.Register(&LevelPrefab{Kind: "geometry"})
	_ = registry.Register(&LevelPrefab{Kind: "tile"})
	return registry

}
