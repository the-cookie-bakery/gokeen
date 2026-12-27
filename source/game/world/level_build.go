package world

import "fmt"
import "gokeen/assets"
import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import "gokeen/game/scripting"
import "gokeen/levels"

// BuildLevel creates the ECS/physics/script representation of a validated
// level. Every geometry instance, tile, and gameplay entity becomes a
// predefined entity in the world.
func BuildLevel(store *assets.Store, level *levels.Level) (*LevelWorld, error) {
	if store == nil || level == nil {

		return nil, fmt.Errorf("WORLD: nil store or level")
	}

	static_mesh, err := BuildStaticMesh(store, level)
	if err != nil {

		return nil, err
	}

	return BuildEntities(level, physics.NewWorld(static_mesh))
}

// BuildEntities builds level entities around an already constructed physics
// world. Session and editor previews use this when collision is supplied by
// the caller.
func BuildEntities(level *levels.Level, physics_world *physics.World) (*LevelWorld, error) {
	if level == nil {

		return nil, fmt.Errorf("WORLD: nil level")
	}

	if physics_world == nil {

		physics_world = physics.NewWorld(nil)
	}

	definition, err := levelDefinition(level)
	if err != nil {

		return nil, err
	}

	registry := NewPrefabRegistry()
	builder := scene.NewBuilder(ecs.NewWorld(), physics_world, registry)
	created, err := builder.Build(definition)
	if err != nil {

		return nil, err
	}

	entities := make(map[string]ecs.EntityID, len(created))
	for source_id, ids := range created {
		if len(ids) > 0 {

			entities[source_id] = ids[0]
		}
	}

	script_engine := script.NewEngine()
	if err := scripting.NewBuiltins().Register(script_engine); err != nil {

		return nil, err
	}
	for _, spec := range level.Scripts {
		if _, err := script_engine.LoadModule(spec.Module); err != nil {
			return nil, fmt.Errorf("WORLD: script %q: %w", spec.ID, err)
		}
	}
	for _, entity := range level.Entities {
		if entity.Script == "" {
			continue
		}
		entity_id, ok := entities[entity.ID]
		if !ok {
			continue
		}
		_ = builder.World().Set(entity_id, script.Component{
			Module:  entity.Script,
			Enabled: true,
		})
	}

	return &LevelWorld{
		ECS:      builder.World(),
		Physics:  physics_world,
		Builder:  builder,
		Entities: entities,
		Scripts:  script_engine,
		Level:    level,
	}, nil
}
