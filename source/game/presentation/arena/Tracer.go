package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/presentation"

type Tracer struct {
	instance *vulkan.MeshInstance
	start    maths.Vec3
	end      maths.Vec3
	ttl      float32
}

// NewTracers creates a deterministic pool of beam tracer instances.
func NewTracers(renderer *vulkan.Renderer, store *assets.Store, count int) ([]Tracer, error) {

	tracers := make([]Tracer, count)
	for i := range tracers {

		inst, err := presentation.AddMeshInstance(renderer, store, "shared/mesh/effect/laser_bolt")
		if err == nil {

			inst.SetTransform(maths.M4Scale(maths.Vec3{}))
			tracers[i].instance = inst

		} else {
			return nil, err
		}

	}
	return tracers, nil

}
