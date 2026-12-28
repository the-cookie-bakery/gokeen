package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/harness/elderagent"
import "gokeen/game/harness/sessionadapter"
import "gokeen/game/session"

// delayedElderConjurer starts the shimmer when the session requests an
// autonomous pickup, then commits the real harness write when the three-second
// fade completes. Nothing physical exists before that commit.
type delayedElderConjurer struct {
	adapter *sessionadapter.Adapter
	sim     *session.Session
	delay   float32
	shimmer func(previews []elderagent.ShimmerPreview, duration float32)
	pending []pendingElderConjure
}

func (d *delayedElderConjurer) ConjureElderItem(owner session.ActorID, item string, position maths.Vec3) bool {

	if d != nil && d.adapter != nil {

		if d.delay > 0 {

			d.pending = append(d.pending, pendingElderConjure{
				owner: owner, item: item, position: position, readyAt: d.sim.Time() + d.delay,
			})
			d.sim.SetElderAim(owner, maths.V3(position.X, position.Y+0.5, position.Z), d.delay)
			if d.shimmer != nil {
				d.shimmer([]elderagent.ShimmerPreview{{
					Center: maths.V3(position.X, position.Y+0.5, position.Z), Size: maths.V3(1, 1, 1),
				}}, d.delay)
			}
			return true

		} else {
			return d.adapter.ConjureElderItem(owner, item, position)

		}
	} else {
		return false
	}

}

func (d *delayedElderConjurer) Update() {

	if d == nil || len(d.pending) == 0 {
		return
	}
	now := d.sim.Time()
	kept := d.pending[:0]
	for _, request := range d.pending {

		if now < request.readyAt {

			kept = append(kept, request)
			continue

		}
		if d.adapter.ConjureElderItem(request.owner, request.item, request.position) == true {
			d.sim.StartElderRelease(request.owner, 0.4)
		}

	}
	d.pending = kept

}
