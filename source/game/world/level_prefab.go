package world

import "fmt"
import "math"
import "gokeen/engine/ecs"
import "gokeen/engine/scene"
import "gokeen/engine/physics"
import "gokeen/game/components"
import "gokeen/levels"
import maths "gokeen/engine/mathematics"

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
	if err := spawner.World().Set(entity_id, transform); err != nil {

		return nil, err
	}

	identity := components.Identity{
		SourceID: placement.ID,
		Type:     p.Kind,
		Name:     placement.ID,
	}
	if err := spawner.World().Set(entity_id, identity); err != nil {

		return nil, err
	}

	if err := spawner.World().Set(entity_id, components.EntityKind{Type: p.Kind, Data: placement.Properties}); err != nil {

		return nil, err
	}

	switch p.Kind {
	case "geometry":
		if geometry, ok := placement.Properties.(components.GeometryRef); ok == true {

			if err := spawner.World().Set(entity_id, geometry); err != nil {

				return nil, err
			}
		}
	case "tile":
		if tile, ok := placement.Properties.(components.TileRef); ok == true {

			if err := spawner.World().Set(entity_id, tile); err != nil {

				return nil, err
			}

			if tile.Kind == "hazard" || tile.Kind == "pole" {

				min := placement.Transform.Position
				max := min.Add(maths.V3(levels.GridSize, levels.GridSize, levels.GridSize))
				if tile.Kind == "hazard" {

					if err := spawner.World().Set(entity_id, components.HazardVolume{ID: placement.ID, Min: min, Max: max}); err != nil {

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
		}
	case "keen_spawn", "yorp_spawn", "garg_spawn", "vorticon_spawn":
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
				Radius:   1.5,
			}); err != nil {

				return nil, err
			}
		}

		fallthrough
	default:
		volume, has_volume := triggerFromProperties(placement.Transform.Position, placement.Properties)
		if has_volume == true {

			if err := spawner.World().Set(entity_id, volume); err != nil {

				return nil, err
			}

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
		}
	}

	return []ecs.EntityID{entity_id}, nil
}

// triggerFromProperties derives a gameplay trigger volume from common
// properties without coupling prefabs to session internals.
func triggerFromProperties(position maths.Vec3, properties any) (components.TriggerVolume, bool) {
	switch props := properties.(type) {
	case levels.CheckpointProps:
		size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true
	case levels.ExitProps:
		size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true
	case levels.SublevelDoorProps:
		size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true
	case levels.TransportDoorProps:
		size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true
	case levels.KeyDoorProps:
		size, radius := props.ResolveVolume(levels.Vec3{1, 3, 1})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true
	case levels.SwitchProps:
		size, radius := props.ResolveVolume(levels.Vec3{1, 2, 1})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true
	case levels.PickupProps:
		return components.TriggerVolume{
			Center: position,
			Radius: 1.5,
		}, true
	default:
		return components.TriggerVolume{}, false
	}
}

// DecodePlacementProperties decodes entity properties from the shared level
// registry so editor, runtime, and validation agree on schemas.
func DecodePlacementProperties(level_type string, properties []byte) (any, error) {
	registry := levels.BuiltinRegistry()
	if registry.Has(level_type) == false {

		return nil, fmt.Errorf("WORLD: unknown level entity type %q", level_type)
	}

	return registry.Decode(level_type, properties)
}

// yawFromTransform extracts horizontal yaw from a transform's rotation.
func yawFromTransform(transform maths.Transform) float32 {
	forward := transform.Rotation.Rotate(maths.V3(0, 0, -1))
	if forward.X == 0 && forward.Z == 0 {

		return 0
	}

	return float32(math.Atan2(float64(forward.X), float64(-forward.Z)))
}
