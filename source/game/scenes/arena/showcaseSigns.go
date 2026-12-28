package arena

import (
	"fmt"

	"gokeen/assets"
	"gokeen/engine/renderers/vulkan"
	"gokeen/game/presentation"
	"gokeen/levels"
)

// addShowcaseSigns instantiates the decorative label props used by the asset
// gallery. Signs are entities rather than geometry instances so their detailed
// text meshes do not have to conform to the level collision grid.
func addShowcaseSigns(renderer *vulkan.Renderer, store *assets.Store, level *levels.Level) ([]*vulkan.MeshInstance, error) {
	if renderer == nil || store == nil || level == nil {
		return nil, nil
	}
	instances := make([]*vulkan.MeshInstance, 0)
	for _, entity := range level.Entities {
		if entity.Type != "showcase_sign" {
			continue
		}
		props, err := levels.DecodeEntityProps[levels.ShowcaseSignProps](entity)
		if err != nil {
			return nil, fmt.Errorf("arena.addShowcaseSigns: %q: %w", entity.ID, err)
		}
		meshID := assets.MeshID("shared/mesh/prop/showcase_sign_" + props.State)
		if _, err := store.Mesh(meshID); err != nil {
			return nil, fmt.Errorf("arena.addShowcaseSigns: %q missing mesh %q: %w", entity.ID, meshID, err)
		}
		instance, err := presentation.AddMeshInstance(renderer, store, meshID)
		if err != nil {
			return nil, fmt.Errorf("arena.addShowcaseSigns: %q: %w", entity.ID, err)
		}
		instance.SetTransform(entity.Transform.Transform().Matrix())
		instances = append(instances, instance)
	}
	return instances, nil
}
