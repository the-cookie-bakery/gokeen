package presentation

import "gokeen/assets"
import "gokeen/engine/renderers/vulkan"
import "gokeen/levels"
import "fmt"

// UploadLevelScene builds and uploads a level render scene.
func UploadLevelScene(renderer *vulkan.Renderer, store *assets.Store, level *levels.Level) error {

	scene, err := BuildLevelScene(store, level)
	if err == nil {
		return renderer.UploadScene(scene)
	} else {
		return fmt.Errorf("presentation.UploadLevelScene: PRESENTATION: build level scene: %w", err)
	}

}
