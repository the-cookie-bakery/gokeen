package arena

import "gokeen/assets"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/presentation"
import "gokeen/levels"
import "fmt"

// addShowcaseSigns instantiates the decorative label props used by the asset
// gallery. Signs are entities rather than geometry instances so their detailed
// text meshes do not have to conform to the level collision grid.
func addShowcaseSigns(renderer *vulkan.Renderer, store *assets.Store, level *levels.Level) ([]*vulkan.MeshInstance, error) {

	if (renderer != nil && store != nil) && level != nil {

		instances := make([]*vulkan.MeshInstance, 0)
		for _, entity := range level.Entities {

			if entity.Type != "showcase_sign" {
				continue
			}
			props, err := levels.DecodeEntityProps[levels.ShowcaseSignProps](entity)
			if err == nil {

				meshID := assets.MeshID("shared/mesh/prop/showcase_sign_" + props.State)
				if _, err := store.Mesh(meshID); err == nil {

					instance, err := presentation.AddMeshInstance(renderer, store, meshID)
					if err == nil {

						instance.SetTransform(entity.Transform.Transform().Matrix())
						instances = append(instances, instance)

					} else {
						return nil, fmt.Errorf("arena.AddShowcaseSigns: %q: %w", entity.ID, err)
					}

				} else {
					return nil, fmt.Errorf("arena.AddShowcaseSigns: %q missing mesh %q: %w", entity.ID, meshID, err)
				}

			} else {
				return nil, fmt.Errorf("arena.AddShowcaseSigns: %q: %w", entity.ID, err)
			}

		}
		return instances, nil

	} else {
		return nil, nil
	}

}
