package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"
import "math"

func updateGargVisual(v *Visual, p gargVisualParams, dt float32, lookup func(session.ActorID) *session.Actor) {

	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if a.Alive == false {

		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if v.deadExploded == false {
			if v.updateEnemyDeath(v.garg, dt) == false {

				if v.deadFor == dt {

					v.garg.ClearLocalPose()
					v.garg.SetPaused(false)
					v.garg.SetClip(levels.StateDie)

				}
				v.garg.Update(dt)

			}
		} else {
			v.garg.Update(dt)
		}

	} else {

		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
		var scan []maths.Transform
		if v.rig != nil {
			look_dir, look_target, look_weight := focusLookInput(a, lookup, p.scale, p.offsetY)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, Airborne: !a.Grounded, LookDir: look_dir, LookWeight: look_weight,
				LookTargetLocal: look_target, HasLookTarget: look_weight > 0,
			})
			scan = arenaIdleBase(v, dt)
		}
		if state := v.airState(dt, v.garg.ClipDuration(levels.StateLand)); state != "" {
			// A Garg can fall off a ledge even though it never initiates a jump.
			seconds := v.airTime
			if state == levels.StateLand {
				seconds = v.garg.ClipDuration(state) - v.landTTL
			}
			local := v.garg.SampleClip(state, seconds)
			v.applyGargPose(local, scan, lookup, dt)
		} else if v.rig == nil {

			v.garg.ClearLocalPose()
			clip := levels.StateThink
			switch {

			case a.Charge == session.ChargeWindup:
				clip = levels.StateAim
				v.garg.SetSpeed(1)

			case a.Charge == session.ChargeDashing:
				clip = levels.StateRun
				v.garg.SetSpeed(2.0)

			case speed > 0.4:
				clip = levels.StateWalk
				v.garg.SetSpeed(1.6)

			default:
				clip = levels.StateThink
				v.garg.SetSpeed(1.0)

			}
			v.garg.SetClip(clip)
			v.garg.Update(dt)

		} else {

			var base []maths.Transform
			if a.Charge == session.ChargeWindup {
				base = v.garg.SampleClip(levels.StateAim, session.GargChargeWindup-a.ChargeTimer)
			} else if speed <= 0.25 {
				base = scan
			}
			local := v.rig.EvaluateBody(base)
			front_sign := actorForwardSign(a.Kind)
			switch a.Charge {

			case session.ChargeWindup:
				// Coil down and forward before the dash.
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.16*front_sign, 0, 0, v.rigModelUnits(-0.023))

			case session.ChargeDashing:
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", -0.22*front_sign, 0, 0, v.rigModelUnits(-0.004))

			case session.ChargeRecover:
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.12*front_sign, 0, 0, v.rigModelUnits(-0.012))

			}
			if v.attackTtl > 0 {

				amt := clampValue(v.attackTtl/0.24, 0, 1)
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", -0.18*amt*front_sign, 0, 0, v.rigModelUnits(0.003*amt))

			}
			v.applyGargPose(local, scan, lookup, dt)

		}

	}
	v.applyZapState(v.garg)
	if v.deadExploded == true {
		v.garg.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {

		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, p.offsetY, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(p.scale, p.scale, p.scale)))
		v.garg.SetTransform(model)

	}

}

func (v *Visual) applyGargPose(local, scan []maths.Transform, lookup func(session.ActorID) *session.Actor, dt float32) {
	// Keep the two authored sway tracks on one uninterrupted clock across
	// gait changes, windup and ledge drops. Each pupil aims independently.
	if len(scan) > 0 && len(scan) == len(local) {
		for _, name := range []string{"eye_l_02", "eye_r_02"} {
			if i := animations.BoneIndex(v.rigSkeleton, name); i >= 0 {
				local[i].Rotation = scan[i].Rotation
			}
		}
	}
	v.applyFlinch(local, "pelvis", 1.2)
	v.applyGargMouth(local, v.actor, lookup, dt)
	v.applyZapConvulsion(local)
	v.rig.ApplyEyes(local)
	v.garg.SetLocalPose(local)
	v.garg.Update(dt)
}
