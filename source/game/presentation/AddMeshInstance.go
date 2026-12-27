package presentation

import "gokeen/assets"
import "gokeen/engine/render"
import "gokeen/engine/renderers/vulkan"

// AddMeshInstance uploads a mesh asset instance through the render adapter.
func AddMeshInstance(renderer *vulkan.Renderer, store *assets.Store, mesh_id assets.MeshID) (*vulkan.MeshInstance, error) {
	return renderer.AddMeshInstance(AssetResources{Store: store}, render.MeshID(mesh_id))
}
