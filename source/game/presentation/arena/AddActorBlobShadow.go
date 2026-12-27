package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/session"

// addActorBlobShadow queues a grounding contact shadow beneath a visible actor.
// It is subtle when the sun shadow map already covers the actor and becomes the
// primary fallback outside the shadow cascades or when shadows are disabled.
func AddActorBlobShadow(renderer *vulkan.Renderer, sys *fx.System, world *physics.Mesh, a *session.Actor) {

	if sys == nil || world == nil || a == nil || a.Alive == false {
		return
	}
	radius := float32(0.9)
	switch a.Kind {

	case session.KindKeen:
		radius = 0.95

	case session.KindYorp:
		radius = 0.62

	case session.KindGarg:
		radius = 1.2

	}
	origin := a.Position.Add(maths.V3(0, 0.25, 0))
	hit, ok := world.Raycast(maths.NewRay(origin, maths.V3(0, -1, 0)), 12)
	if ok == false || hit.Normal.Y < 0.5 {
		return
	}
	height := origin.Y - hit.Point.Y
	if height < 0 {
		height = 0
	}
	alpha := float32(0.42)
	if height > 0.25 {
		alpha *= clampValue(1-(height-0.25)/5.0, 0, 1)
	}
	if alpha <= 0.01 {
		return
	}
	if renderer != nil && renderer.ShadowCoversPoint(a.Position) {
		alpha *= 0.3
	}
	sys.AddBlobShadow(hit.Point, hit.Normal, radius*(1+height*0.06), alpha)

}
