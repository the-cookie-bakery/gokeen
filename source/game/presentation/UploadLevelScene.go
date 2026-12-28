package presentation

import "gokeen/assets"
import "gokeen/engine/renderers/vulkan"
import "gokeen/levels"
import "fmt"

// UploadLevelScene builds and uploads a level render scene.
func UploadLevelScene(renderer *vulkan.Renderer, store *assets.Store, level *levels.Level) (Fleet, error) {

	scene, err := BuildLevelScene(store, level)
	if err == nil {
		if err := renderer.UploadScene(scene); err == nil {
			return AddSpaceships(renderer, store, level)
		} else {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("presentation.UploadLevelScene: PRESENTATION: build level scene: %w", err)
	}

}
