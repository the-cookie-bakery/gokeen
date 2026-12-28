package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"
import "math"

func updateVorticonVisual(v *Visual, scale, offset_y, dt float32, lookup func(session.ActorID) *session.Actor) {

	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	v.gruntAiming = false
	if a.Alive == false {

		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if v.deadExploded == false {
			if v.updateEnemyDeath(v.vorticon, dt) == false {

				if v.deadFor == dt {

					v.vorticon.ClearLocalPose()
					v.vorticon.SetPaused(false)
					v.vorticon.SetClip(levels.StateDie)

				}
				v.vorticon.Update(dt)

			}
		} else {
			v.vorticon.Update(dt)
		}

	} else {

		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
		state := v.airState(dt, v.vorticon.ClipDuration(levels.StateLand))
		if a.Kind == session.KindVorticonElder && a.ElderReleaseTimer > 0 {
			state = levels.StateAttack
		} else if a.Kind == session.KindVorticonElder && (a.ElderAimTimer > 0 || a.ElderCastTimer > 0) {
			state = levels.StateAim
		} else {
			switch {

			case a.AlertTimer > 0 && a.Grounded:
				state = levels.StateAlert

			case v.attackTtl > 0 || v.fireTtl > 0:
				state = levels.StateAttack

			case state == "" && speed < .35:
				state = levels.StateThink
				if a.Focus != 0 && a.Kind != session.KindVorticonElder {
					state = levels.StateAim
				}

			}
		}
		if state == "" && a.Kind == session.KindVorticonElder {
			state = levels.StateWalk
		}
		v.gruntAiming = a.Kind == session.KindVorticonGrunt && state == levels.StateAim
		if state != "" {

			v.vorticon.ClearLocalPose()
			v.vorticon.SetPaused(false)
			rate := float32(1)
			if a.Kind == session.KindVorticonElder {

				if state == levels.StateWalk {
					rate = clampValue(speed/1.35, .55, 1.45)
				}
				if state == levels.StateAttack {
					rate = v.vorticon.ClipDuration(state) / .4
				}

			}
			v.vorticon.SetSpeed(rate)
			v.vorticon.SetClip(state)
			v.vorticon.Update(dt)

		} else if v.rig == nil {

			v.vorticon.ClearLocalPose()
			if speed > 5.2 {

				v.vorticon.SetPaused(false)
				v.vorticon.SetClip(levels.StateRun)
				v.vorticon.SetSpeed(1.25)

			} else if speed > 0.35 {

				v.vorticon.SetPaused(false)
				v.vorticon.SetClip(levels.StateWalk)
				v.vorticon.SetSpeed(1.6)

			} else {

				v.vorticon.SetPaused(false)
				v.vorticon.SetClip(levels.StateIdle)
				v.vorticon.SetSpeed(1.0)

			}
			v.vorticon.Update(dt)

		} else {

			look_dir, look_target, look_weight := focusLookInput(a, lookup, scale, offset_y)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, Airborne: !a.Grounded,
				LookDir: look_dir, LookWeight: look_weight,
				LookTargetLocal: look_target, HasLookTarget: look_weight > 0,
			})
			local := v.rig.Evaluate(nil)
			v.applyFlinch(local, "pelvis", 0.6)
			v.applyZapConvulsion(local)
			v.vorticon.SetLocalPose(local)
			v.vorticon.Update(dt)

		}

	}
	v.applyZapState(v.vorticon)
	if v.deadExploded == true {
		v.vorticon.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {

		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, offset_y, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		v.vorticon.SetTransform(model)

	}

}
