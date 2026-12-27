package arena

import "gokeen/assets"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/presentation"

// NewViewmodelGun creates the first-person overlay gun instance.
func NewViewmodelGun(renderer *vulkan.Renderer, store *assets.Store) (*vulkan.MeshInstance, error) {
	return presentation.AddMeshInstance(renderer, store, "shared/mesh/item/gun")
}
