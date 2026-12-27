package arena

import "gokeen/engine/fx"
import "gokeen/engine/renderers/vulkan"

func ApplyFXLights(renderer *vulkan.Renderer, sys *fx.System) {

	if renderer == nil || sys == nil {

		if renderer != nil {
			renderer.SetDynamicLights(nil)
		}
		return

	}
	active := sys.ActiveLights()
	if len(active) == 0 {

		renderer.SetDynamicLights(nil)
		return

	}
	out := make([]vulkan.DynamicLight, 0, len(active))
	for _, l := range active {
		out = append(out, vulkan.DynamicLight{
			Position: l.Position, Color: l.Color, Radius: l.Radius, Intensity: l.Intensity,
		})
	}
	renderer.SetDynamicLights(out)

}
