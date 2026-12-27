package world

import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import "gokeen/game/scripting"
import "gokeen/levels"
import "fmt"

// BuildEntities builds level entities around an already constructed physics
// world. Session and editor previews use this when collision is supplied by
// the caller.
func BuildEntities(level *levels.Level, physics_world *physics.World) (*LevelWorld, error) {

	if level != nil {

		if physics_world == nil {

			physics_world = physics.NewWorld(nil)
		}

		definition, err := levelDefinition(level)
		if err == nil {

			registry := NewPrefabRegistry()
			builder := scene.NewBuilder(ecs.NewWorld(), physics_world, registry)
			created, err := builder.Build(definition)
			if err == nil {

				entities := make(map[string]ecs.EntityID, len(created))
				for source_id, ids := range created {
					if len(ids) > 0 {

						entities[source_id] = ids[0]
					}
				}

				script_engine := script.NewEngine()
				if err := scripting.NewBuiltins().Register(script_engine); err == nil {

					for _, spec := range level.Scripts {
						if _, err := script_engine.LoadModule(spec.Module); err != nil {
							return nil, fmt.Errorf("world.BuildEntities: WORLD: script %q: %w", spec.ID, err)
						}
					}
					for _, entity := range level.Entities {

						if entity.Script == "" {
							continue
						}
						entity_id, ok := entities[entity.ID]
						if ok == false {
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

				} else {
					return nil, err
				}

			} else {
				return nil, err
			}

		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("world.BuildEntities: WORLD: nil level")
	}

}
