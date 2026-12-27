package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "math"

func updateKeenVisual(v *Visual, scale, offset_y, dt float32) {

	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if a.Alive == false {

		v.deadFor += dt
		v.keen.ClearLocalPose()
		v.keen.SetPaused(false)
		v.keen.SetClip("die")
		v.keen.Update(dt)

	} else {

		v.deadFor = 0
		if v.rig == nil {

			v.keen.ClearLocalPose()
			switch {

			case !a.Grounded:
				v.keen.SetPaused(false)
				v.keen.SetClip("jump")

			case speed > 0.35:
				v.keen.SetPaused(false)
				v.keen.SetClip("walk")

			default:
				v.keen.SetClip("walk")
				v.keen.SetPaused(true)

			}

		} else {
			// Local forward is model -Z rotated by yaw.
			fwd_x := float32(math.Sin(float64(a.Yaw)))
			fwd_z := -float32(math.Cos(float64(a.Yaw)))
			forward := a.Velocity.X*fwd_x + a.Velocity.Z*fwd_z
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, ForwardSpeed: forward,
				Airborne: !a.Grounded, VerticalVelocity: a.Velocity.Y,
				Holding: true, AimPitch: a.Pitch,
				FireKick: clampValue(v.fireTtl/0.16, 0, 1),
			})
			local := v.rig.Evaluate(nil)
			v.applyFlinch(local, "ShoulderC", 1.0)
			v.keen.SetLocalPose(local)

		}
		v.keen.SetHeadPitch(clampValue(-a.Pitch, -0.7, 0.7))
		v.keen.Update(dt)

	}
	flash := float32(0)
	if a.Alive && a.HitFlash > 0 {
		flash = clampValue(a.HitFlash/0.16, 0, 1)
	}
	v.keen.SetFlash(flash)
	rot := actorVisualRotation(a)
	model := maths.M4Translate(a.Position.Add(maths.V3(0, offset_y, 0))).
		Mul(maths.M4Rotation(rot)).
		Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
	v.keen.SetTransform(model)
	if v.gun != nil {
		if a.Alive == false {
			v.gun.SetTransform(maths.M4Scale(maths.Vec3{}))
		} else if hand, ok := v.keen.BoneModelPosition("HandR"); ok == true {

			hand_world := model.TransformPoint(hand)
			aim := session.AimDirection(a.Yaw, a.Pitch)
			right := aim.Cross(maths.V3(0, 1, 0))
			if right.LengthSquared() < 1e-6 {
				right = maths.V3(1, 0, 0)
			}
			right = right.Normalize()
			kick := clampValue(v.fireTtl/0.16, 0, 1)
			gun_pos := hand_world.Add(aim.Scale(0.10 - 0.07*kick)).Add(right.Scale(-0.035))
			gun_rot := QuatFromForward(aim).Mul(maths.QFromAxisAngle(maths.V3(1, 0, 0), -0.16*kick))
			v.gun.SetTransform(maths.M4Translate(gun_pos).
				Mul(maths.M4Rotation(gun_rot)).
				Mul(maths.M4Scale(maths.V3(0.45, 0.45, 0.45))))

		}
	}

}
