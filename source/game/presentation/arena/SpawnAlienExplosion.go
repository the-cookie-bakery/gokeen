package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/game/session"

// spawnAlienExplosion plays the delayed gore blast when an alien's death
// animation finishes. Gore Off gets a clean energy burst instead of blood.
func SpawnAlienExplosion(sys *fx.System, world *physics.Mesh, a *session.Actor, gore int) {

	if sys == nil || a == nil {
		return
	}
	switch gore {

	case 0:
		sys.GoreScale = 0

	case 1:
		sys.GoreScale = 0.5

	default:
		sys.GoreScale = 1

	}
	big := a.Kind == session.KindGarg
	// The corpse has already fallen; center the splatter on the ground body.
	center := a.Position.Add(maths.V3(0, 0.45, 0))
	if big == true {
		center = a.Position.Add(maths.V3(0, 0.70, 0))
	} else if a.Kind == session.KindVorticon {
		center = a.Position.Add(maths.V3(0, 0.55, 0))
	}
	col := bloodColor(a.Kind)
	if gore == 0 {

		sys.SpawnShockRing(center, [4]float32{0.95, 0.72, 0.42, 0.8}, 3.0, 0.26)
		sys.SpawnRing(center, [4]float32{1.0, 0.65, 0.32, 0.65}, 2.4, 0.3)
		sys.SpawnGlow(center, [4]float32{1.0, 0.72, 0.38, 0.75}, 1.1, 0.22)
		sys.SpawnDust(a.Position, [4]float32{0.5, 0.45, 0.4, 0.35}, 6)
		return

	}
	sys.BloodExplode(world, a.Position, col, big)

}
