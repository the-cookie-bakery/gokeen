package world

import "gokeen/engine/scene"
import "gokeen/game/components"
import "gokeen/levels"
import "fmt"

// levelDefinition converts a level's geometry, tiles, and entities into
// generic scene placements.
func levelDefinition(level *levels.Level) (*scene.Definition, error) {

	definition := &scene.Definition{}
	for _, geometry := range level.Geometry {

		visible := true
		if geometry.Visible != nil {

			visible = *geometry.Visible
		}

		definition.Placements = append(definition.Placements, scene.Placement{
			ID:        geometry.ID,
			Prefab:    "geometry",
			Transform: geometry.Transform.Transform(),
			Properties: components.GeometryRef{
				Mesh:      geometry.Mesh,
				Collision: geometry.Collision,
				Visible:   visible,
			},
		})

	}

	for index, tile := range level.Tiles {

		light_type := ""
		light_visible := false
		if tile.Light != nil {

			light_type = tile.Light.Type
			light_visible = tile.Light.Visible

		}

		definition.Placements = append(definition.Placements, scene.Placement{
			ID:     tile.ID,
			Prefab: "tile",
			Transform: levels.TransformSpec{
				Position: tile.Position,
				Rotation: tile.Rotation,
			}.Transform(),
			Properties: components.TileRef{
				Index:        uint32(index),
				Kind:         tile.Kind,
				LightType:    light_type,
				LightVisible: light_visible,
			},
		})

	}

	for _, entity := range level.Entities {

		props, err := DecodePlacementProperties(entity.Type, entity.Properties)
		if err == nil {
			definition.Placements = append(definition.Placements, scene.Placement{
				ID:         entity.ID,
				Prefab:     entity.Type,
				Transform:  entity.Transform.Transform(),
				Properties: props,
			})
		} else {
			return nil, fmt.Errorf("world.LevelDefinition: WORLD: entity %q: %w", entity.ID, err)
		}

	}

	return definition, nil

}
