package presentation

import "gokeen/assets"
import "gokeen/engine/animations"
import "gokeen/engine/render"
import "gokeen/engine/renderers/vulkan"

// AddSkinnedInstance uploads a skinned mesh instance through the render
// adapter.
func AddSkinnedInstance(renderer *vulkan.Renderer, store *assets.Store, mesh_id assets.MeshID, clips map[string]animations.ClipID) (*vulkan.SkinnedInstance, error) {
	return renderer.AddSkinnedInstance(AssetResources{Store: store}, render.MeshID(mesh_id), clips)
}
