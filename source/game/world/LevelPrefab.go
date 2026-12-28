package world

import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/engine/scene"
import "gokeen/game/components"
import "gokeen/levels"

// LevelPrefab spawns one predefined entity kind from a level placement.
type LevelPrefab struct {
	Kind string
}

// Type returns the prefab type name.
func (p *LevelPrefab) Type() string {
	return p.Kind
}

// Spawn creates the ECS entity and its gameplay-specific components.
func (p *LevelPrefab) Spawn(spawner scene.Spawner, placement scene.Placement) ([]ecs.EntityID, error) {

	entity_id := spawner.World().Create()
	transform := components.Transform{}
	transform.Reset(placement.Transform)
	if err := spawner.World().Set(entity_id, transform); err == nil {

		identity := components.Identity{
			SourceID: placement.ID,
			Type:     p.Kind,
			Name:     placement.ID,
		}
		if err := spawner.World().Set(entity_id, identity); err == nil {
			if err := spawner.World().Set(entity_id, components.EntityKind{Type: p.Kind, Data: placement.Properties}); err == nil {

				switch p.Kind {

				case "geometry":
					if geometry, ok := placement.Properties.(components.GeometryRef); ok == true {

						if err := spawner.World().Set(entity_id, geometry); err != nil {

							return nil, err
						}
					}

				case "tile":
					if tile, ok := placement.Properties.(components.TileRef); ok == true {

						if err := spawner.World().Set(entity_id, tile); err == nil {
							if levels.IsHazard(tile.Kind) || tile.Kind == "pole" {

								min := placement.Transform.Position
								max := min.Add(maths.V3(levels.GridSize, levels.GridSize, levels.GridSize))
								if levels.IsHazard(tile.Kind) == true {

									if err := spawner.World().Set(entity_id, components.HazardVolume{TileIndex: tile.Index, Kind: tile.Kind, ID: placement.ID, Min: min, Max: max}); err != nil {

										return nil, err
									}
								} else {

									if err := spawner.World().Set(entity_id, components.PoleVolume{ID: placement.ID, Min: min, Max: max}); err != nil {

										return nil, err
									}
								}

								if spawner.Physics() != nil {

									half := max.Sub(min).Scale(0.5)
									body_id := spawner.Physics().AddBody(physics.Body{
										Owner: uint64(entity_id), Motion: physics.MotionTrigger, Shape: physics.ShapeBox,
										Position: min.Add(half), HalfExtents: half,
										Layer: physics.LayerTrigger, Mask: physics.LayerWorld,
									})
									if err := spawner.World().Set(entity_id, components.Collider{
										Body: body_id, Height: half.Y * 2, Trigger: true,
										Layer: physics.LayerTrigger, Mask: physics.LayerWorld,
									}); err != nil {

										return nil, err
									}

								}

							}
						} else {
							return nil, err
						}

					}

				case "keen_spawn", "yorp_spawn", "garg_spawn", "vorticon_spawn", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn", "vorticon_elder_spawn", "robot_spawn":
					kind := p.Kind
					slot := 0
					if props, ok := placement.Properties.(levels.SpawnProps); ok == true {

						slot = props.Slot
					}

					if err := spawner.World().Set(entity_id, components.SpawnPoint{
						Kind: kind,
						Slot: slot,
						Yaw:  yawFromTransform(placement.Transform),
					}); err != nil {

						return nil, err
					}

				case "yorp":
					spawn := components.SpawnPoint{Kind: "yorp"}
					spawn.Yaw = yawFromTransform(placement.Transform)
					if err := spawner.World().Set(entity_id, spawn); err != nil {

						return nil, err
					}

				case "pickup":
					if props, ok := placement.Properties.(levels.PickupProps); ok == true {

						if err := spawner.World().Set(entity_id, components.Pickup{
							ID:       placement.ID,
							Item:     props.Item,
							Amount:   props.Amount,
							Score:    props.Score,
							Position: placement.Transform.Position,
							Radius:   .5,
						}); err != nil {

							return nil, err
						}
					}

					fallthrough

				default:
					volume, has_volume := triggerFromProperties(placement.Transform.Position, placement.Properties)
					if has_volume == true {

						if err := spawner.World().Set(entity_id, volume); err == nil {
							if spawner.Physics() != nil {

								body := physics.Body{
									Owner:    uint64(entity_id),
									Motion:   physics.MotionTrigger,
									Layer:    2,
									Mask:     1,
									Position: volume.Center,
								}
								if volume.Radius > 0 {

									body.Shape = physics.ShapeSphere
									body.Radius = volume.Radius

								} else {

									body.Shape = physics.ShapeBox
									body.HalfExtents = volume.Size.Scale(0.5)

								}

								body_id := spawner.Physics().AddBody(body)
								if err := spawner.World().Set(entity_id, components.Collider{
									Body: body_id, Radius: volume.Radius, Height: volume.Size.Y, Trigger: true,
									Layer: physics.LayerTrigger, Mask: physics.LayerWorld,
								}); err != nil {

									return nil, err
								}

							}
						} else {
							return nil, err
						}

					}

				}

				return []ecs.EntityID{entity_id}, nil

			} else {
				return nil, err
			}
		} else {
			return nil, err
		}

	} else {
		return nil, err
	}

}
