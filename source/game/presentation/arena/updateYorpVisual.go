package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"
import "math"

func updateYorpVisual(v *Visual, scale, offset_y, dt float32, lookup func(session.ActorID) *session.Actor) {

	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if a.Alive == false {

		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if v.deadExploded == false {
			if v.updateEnemyDeath(v.yorp, dt) == false {

				if v.deadFor == dt {

					v.yorp.ClearLocalPose()
					v.yorp.SetPaused(false)
					v.yorp.SetClip(levels.StateDie)

				}
				v.yorp.Update(dt)

			}
		} else {
			v.yorp.Update(dt)
		}

	} else {

		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
		if state := v.airState(dt, v.yorp.ClipDuration(levels.StateLand)); state != "" {
			seconds := v.yorp.ClipDuration(state) - v.landTTL
			if state == levels.StateJump {
				// Fit the tuck to ballistic flight and hold the final frame on long falls.
				profile := a.Profile()
				seconds = v.airTime * v.yorp.ClipDuration(state) * profile.Gravity / (2 * profile.JumpSpeed)
			}
			v.applyYorpPose(v.yorp.SampleClip(state, seconds), dt)
		} else if v.rig == nil {
			// Fallback for assets without a usable rig.
			v.yorp.ClearLocalPose()
			if speed > 0.35 {

				v.yorp.SetPaused(false)
				v.yorp.SetClip(levels.StateWalk)
				v.yorp.SetSpeed(1.6)

			} else {

				v.yorp.SetClip(levels.StateThink)
				v.yorp.SetPaused(false)
				v.yorp.SetSpeed(1.0)

			}
			v.yorp.Update(dt)

		} else {

			look_dir, look_target, look_weight := focusLookInput(a, lookup, scale, offset_y)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, Airborne: !a.Grounded,
				LookDir: look_dir, LookWeight: look_weight,
				LookTargetLocal: look_target, HasLookTarget: look_weight > 0,
			})
			if v.eyeImpulsePending && v.hitTtl > 0 {

				dir_local := worldToActorLocal(a, v.hitDir)
				v.rig.ImpulseEyes(1.1, dir_local.X*1.8)
				v.eyeImpulsePending = false

			}
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			v.applyYorpPose(v.rig.Evaluate(base), dt)

		}

	}
	v.applyZapState(v.yorp)
	if v.deadExploded == true {
		v.yorp.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {

		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, offset_y, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		v.yorp.SetTransform(model)

	}

}

// Melee hits can occur before the leap or landing recovery has finished.
func (v *Visual) applyYorpPose(local []maths.Transform, dt float32) {
	v.applyFlinch(local, "pelvis", 0.9)
	if v.attackTtl > 0 && v.rigSkeleton != nil {
		amt := clampValue(v.attackTtl/0.24, 0, 1)
		applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.22*amt*actorForwardSign(v.actor.Kind), 0, 0, v.rigModelUnits(-0.015*amt))
	}
	v.applyZapConvulsion(local)
	v.yorp.SetLocalPose(local)
	v.yorp.Update(dt)
}
