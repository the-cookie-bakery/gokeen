package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"
import "math"

const keenGunScale = float32(0.41)

// Centre of the curled fingers in keen_model.py, converted from Blender to engine axes.
var keenHandGripBind = maths.V3(-0.2382, 0.3770, 0)

// Midpoint of gun_grip in unscaled engine coordinates.
var keenGunGripLocal = maths.V3(0.04, -0.17, 0.395)

func updateKeenVisual(v *Visual, scale, offset_y, dt float32) {

	v.tickImpulses(dt)
	a := v.actor
	rot := actorVisualRotation(a)
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if a.Alive == false {

		v.reading = keenReading{}
		v.deadFor += dt
		v.keen.ClearLocalPose()
		v.keen.SetPaused(false)
		v.keen.SetHeadPitch(0)
		if v.deadFor >= v.keen.ClipDuration(levels.StateDie) {
			v.keen.SetClip(levels.StateDead)
		} else {
			v.keen.SetClip(levels.StateDie)
		}
		v.keen.Update(dt)

	} else if a.Dodge.Remaining > 0 {

		v.reading = keenReading{}
		v.keenBase = nil
		v.landTTL, v.deadFor, v.airTime = 0, 0, 0
		state := levels.StateDodgeForward
		yaw := session.YawFromDirection(a.Dodge.Travel)
		switch a.Dodge.Direction {

		case session.DodgeBackward:

			state = levels.StateDodgeBackward
			yaw += maths.Pi

		case session.DodgeLeft:

			state = levels.StateDodgeLeft
			yaw += maths.Pi / 2

		case session.DodgeRight:

			state = levels.StateDodgeRight
			yaw -= maths.Pi / 2

		}
		rot = maths.QFromAxisAngle(maths.V3(0, 1, 0), -yaw+actorVisualYawOffset(a.Kind))
		v.keen.SetHeadPitch(0)
		v.keen.SetLocalPose(v.keen.SampleClip(state, a.DodgePhase()*v.keen.ClipDuration(state)))
		v.keen.Update(dt)

	} else if a.SpecialActive == true {

		v.reading = keenReading{}
		v.keenBase = nil
		v.landTTL, v.deadFor = 0, 0
		state := levels.StateSpecial
		speed := a.Profile().JumpSpeed
		if a.Boosted == true {

			state = levels.StateSpecialJump
			speed *= float32(math.Sqrt(3))

		}
		phase := clampValue(.5*(1-a.Velocity.Y/speed), 0, 1)
		if a.Grounded == true {

			state = levels.StateSpecialLand
			phase = clampValue(a.BounceTime/session.PogoContactTime, 0, 1)

		}
		v.keen.SetHeadPitch(0)
		v.keen.SetLocalPose(v.keen.SampleClip(state, phase*v.keen.ClipDuration(state)))
		v.keen.Update(dt)

	} else {

		v.deadFor = 0
		state := v.airState(dt, v.keen.ClipDuration(levels.StateLand))
		switch {

		case state == "" && v.fireTtl > 0:
			state = levels.StateAttack

		case v.rig == nil && v.hitTtl > 0:
			state = levels.StateHurt

		case state == "" && a.AlertTimer > 0 && speed <= .35:
			state = levels.StateAlert

		case state == "" && speed > 5.2:
			state = levels.StateRun

		case state == "" && speed > .35:
			state = levels.StateWalk

		case state == "":
			state = levels.StateAim

		}
		guard := float32(0)
		if v.rig == nil {

			v.keen.ClearLocalPose()
			v.keen.SetPaused(false)
			v.keen.SetClip(state)

		} else {
			// Local forward is model -Z rotated by yaw.
			fwd_x := float32(math.Sin(float64(a.Yaw)))
			fwd_z := -float32(math.Cos(float64(a.Yaw)))
			forward := a.Velocity.X*fwd_x + a.Velocity.Z*fwd_z
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, ForwardSpeed: forward,
				Airborne: !a.Grounded, VerticalVelocity: a.Velocity.Y,
				AuthoredAirPose: state == levels.StateJump || state == levels.StateLand,
				Holding:         true, AimPitch: a.Pitch,
				FireKick: clampValue(v.fireTtl/0.16, 0, 1),
			})
			if v.keenState != state {
				v.keenState, v.rigTime = state, 0
			}
			v.rigTime += dt
			seconds := v.rigTime
			switch state {

			case levels.StateAlert:
				seconds = session.AlertDuration - a.AlertTimer

			case levels.StateAttack:
				seconds = (1 - v.fireTtl/.16) * v.keen.ClipDuration(state)

			case levels.StateJump:
				// Velocity tracks the actual apex and extension, even if a
				// ceiling cuts the jump short. Long falls hold the last pose.
				phase := clampValue(.5*(1-a.Velocity.Y/a.Profile().JumpSpeed), 0, 1)
				seconds = phase * v.keen.ClipDuration(state)

			case levels.StateLand:
				seconds = v.keen.ClipDuration(state) - v.landTTL

			}
			base := v.keen.SampleClip(state, seconds)
			if v.keenBase != nil && v.rigTime < .08 && (state == levels.StateJump || state == levels.StateWalk || state == levels.StateRun) {
				// Ease into/out of the arm swing, but never delay foot contact.
				base = animations.BlendLocal(v.keenBase, base, animations.SmoothStep(v.rigTime/.08))
			}
			v.keenBase = base
			local := v.rig.Evaluate(base)
			if a.AlertTimer > 0 && (state == levels.StateWalk || state == levels.StateRun) {

				// Keep the stride and pistol arm independent of the reaction.
				reaction := v.keen.SampleClip(levels.StateAlert, session.AlertDuration-a.AlertTimer)
				for i, bone := range v.rigSkeleton.Bones {
					if bone.Name == "Head" || bone.Name == "ShoulderL" || bone.Name == "ElbowL" {
						local[i].Rotation = reaction[i].Rotation
					}
				}

			}
			aim := session.AimDirection(a.Yaw, a.Pitch)
			kick := clampValue(v.fireTtl/0.16, 0, 1)
			alignKeenHoldingHand(local, v.rigSkeleton, a, aim, kick)
			// Layer the guard after aiming IK so it can raise the pistol
			// without interrupting an airborne pose or planted feet.
			if v.hitTtl > 0 {

				elapsed := v.keen.ClipDuration(levels.StateHurt) - v.hitTtl
				guard = animations.SmoothStep(min(elapsed, v.hitTtl) / .08)
				hurt := v.keen.SampleClip(levels.StateHurt, elapsed)
				for i, bone := range v.rigSkeleton.Bones {
					switch bone.Name {

					case "Spine", "ShoulderC", "Head", "ShoulderR", "ElbowR", "WristR", "HandR", "ShoulderL", "ElbowL":
						local[i].Rotation = local[i].Rotation.Slerp(hurt[i].Rotation, guard)
					}
				}

			}
			v.keen.SetLocalPose(v.blendReading(local, speed, dt))

		}
		v.keen.SetHeadPitch(clampValue(-a.Pitch, -0.7, 0.7) * v.KeenGunWeight() * (1 - guard))
		v.keen.Update(dt)

	}
	flash := float32(0)
	if a.Alive && a.HitFlash > 0 {
		flash = clampValue(a.HitFlash/0.16, 0, 1)
	}
	v.keen.SetFlash(flash)
	model := maths.M4Translate(a.Position.Add(maths.V3(0, offset_y, 0))).
		Mul(maths.M4Rotation(rot)).
		Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
	v.keen.SetTransform(model)
	v.placeKeenGun(model, a.Alive, v.hitTtl > 0)

}
