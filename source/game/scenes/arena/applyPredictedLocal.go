package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

func applyPredictedLocal(dst *session.Actor, predictor *session.Predictor, offset maths.Vec3, latest session.Snapshot, local_index int) {

	if dst == nil || predictor == nil {
		return
	}
	*dst = predictor.Actor
	dst.Position = predictor.Actor.Position.Add(offset)
	// Keep authoritative HUD/combat fields (health, ammo, reload, respawn
	// state) from the newest snapshot, even when a fixed tick has not reconciled
	// the movement prediction yet.
	for i := range latest.Actors {

		a := latest.Actors[i]
		if a.Kind == session.KindKeen && a.Owner == local_index {

			pos, vel, yaw, pitch, grounded := dst.Position, dst.Velocity, dst.Yaw, dst.Pitch, dst.Grounded
			*dst = a
			if predictor.Actor.Alive && a.Alive {

				dst.Position, dst.Velocity, dst.Yaw, dst.Pitch, dst.Grounded = pos, vel, yaw, pitch, grounded
				dst.SpecialActive, dst.Boosted, dst.BounceTime = predictor.Actor.SpecialActive, predictor.Actor.Boosted, predictor.Actor.BounceTime
				dst.Dodge = predictor.Actor.Dodge

			}
			return

		}

	}

}
