package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "math"

func updateVorticonVisual(v *Visual, scale, offset_y, dt float32, lookup func(session.ActorID) *session.Actor) {

	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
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
					v.vorticon.SetClip("die")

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
		if v.rig == nil {

			v.vorticon.ClearLocalPose()
			if speed > 0.35 {

				v.vorticon.SetPaused(false)
				v.vorticon.SetClip("walk")
				v.vorticon.SetSpeed(1.6)

			} else {

				v.vorticon.SetPaused(false)
				v.vorticon.SetClip("idle")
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
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			local := v.rig.Evaluate(base)
			v.applyFlinch(local, "pelvis", 0.6)
			if v.fireTtl > 0 {

				amt := clampValue(v.fireTtl/0.16, 0, 1)
				applyBodyPoseOffset(local, v.rigSkeleton, "spine_02", -0.11*amt, 0, 0, v.rigModelUnits(0.003*amt))
				applyBodyPoseOffset(local, v.rigSkeleton, "upper_arm_r", 0.16*amt, 0, 0, 0)

			}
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
