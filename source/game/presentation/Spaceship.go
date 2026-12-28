package presentation

import "gokeen/assets"
import "gokeen/engine/animations"
import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"

// Spaceship owns the craft's animated mesh and engine emitter clock.
type Spaceship struct {
	instance *vulkan.SkinnedInstance
	wrecked  bool
	elapsed  float32
}

func NewSpaceship(renderer *vulkan.Renderer, store *assets.Store, is_wrecked bool) (*Spaceship, error) {

	inst, err := AddSkinnedInstance(renderer, store, "shared/mesh/prop/spaceship", map[string]animations.ClipID{
		"idle":    "shared/clip/prop/spaceship_idle",
		"wrecked": "shared/clip/prop/spaceship_wrecked",
	})
	if err == nil {

		if is_wrecked == true {
			inst.SetClip("wrecked")
		} else {
			inst.SetClip("idle")
		}
		return &Spaceship{instance: inst, wrecked: is_wrecked}, nil

	} else {
		return nil, err
	}

}

func (ship *Spaceship) Update(model maths.Mat4, sys *fx.System, dt float32) {

	ship.instance.SetTransform(model)
	ship.instance.Update(dt)
	if ship.wrecked && sys != nil {

		ship.elapsed += min(dt, .1)
		point, ok := ship.instance.SkinnedPoint("Engine", maths.V3(0, 1.75, -2.62))
		if ok == true {
			for ship.elapsed >= 1.0/30 {

				fx.Fire(sys, model.TransformPoint(point))
				ship.elapsed -= 1.0 / 30

			}
		}

	}

}
