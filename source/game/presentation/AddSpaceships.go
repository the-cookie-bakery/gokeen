package presentation

import "gokeen/assets"
import "gokeen/engine/renderers/vulkan"
import "gokeen/levels"

// AddSpaceships binds the level's animated landing craft to the uploaded scene.
func AddSpaceships(renderer *vulkan.Renderer, store *assets.Store, level *levels.Level) (Fleet, error) {

	ships := Fleet{}
	for _, entity := range level.Entities {

		if entity.Type != "spaceship" {
			continue
		}
		props, err := levels.DecodeEntityProps[levels.SpaceshipProps](entity)
		if err == nil {

			ship, err := NewSpaceship(renderer, store, props.Wrecked)
			if err == nil {
				ships = append(ships, landedShip{ship, entity.Transform.Transform().Matrix()})
			} else {
				return nil, err
			}

		} else {
			return nil, err
		}

	}
	return ships, nil

}
