package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

// spawnZapArcs creates the external half of electrocution: short branching
// discharges around the target plus sparks and a cold light pulse. The
// surface filaments are drawn by the skinned material shader.
func spawnZapArcs(sys *fx.System, ev session.Event, kind session.ActorKind) {

	if sys == nil {
		return
	}
	size := float32(0.55)
	if kind == session.KindGarg {
		size = 0.95
	} else if kind == session.KindVorticon {
		size = 0.68
	}
	seed := mixUint64(uint64(ev.Tick)*0x9e3779b97f4a7c15, uint64(ev.Target)*0xbf58476d1ce4e5b9^uint64(ev.Actor))
	center := ev.Point
	for i := 0; i < 6; i++ {

		s := mixUint64(seed, uint64(i+1)*0x94d049bb133111eb)
		off_a := maths.V3((arcUnit(s)-0.5)*size*2.0, (arcUnit(s>>7)-0.35)*size*1.8, (arcUnit(s>>14)-0.5)*size*2.0)
		off_b := maths.V3((arcUnit(s>>21)-0.5)*size*2.0, (arcUnit(s>>28)-0.35)*size*1.8, (arcUnit(s>>35)-0.5)*size*2.0)
		start := center.Add(off_a)
		end := center.Add(off_b)
		if i >= 4 {
			// Two arcs jump toward the floor to ground the discharge.
			end = maths.V3(end.X, center.Y-size*0.9, end.Z)
		}
		sys.LightningArc(start, end, mixUint64(seed, uint64(i+17)), 0.024+0.012*arcUnit(s>>45), 0.11+0.08*arcUnit(s>>49))

	}
	sys.SpawnGlow(center, [4]float32{0.55, 0.86, 1.0, 0.66}, 0.30+size*0.35, 0.12)
	sys.AddLight(center, [3]float32{0.30, 0.64, 1.0}, 6.0+size*5.0, 2.1, 0.16)

}
