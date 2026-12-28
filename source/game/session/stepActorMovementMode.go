package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "math"

func stepActorMovementMode(world physics.Space, a *Actor, wish maths.Vec3, is_jump, is_charging bool, dt, climb float32, is_pole_active bool) bool {

	p := profiles[a.Kind]
	if a.Dodge.Remaining > 0 {

		speed := a.Dodge.speed(p, dt)
		a.Velocity.X = a.Dodge.Travel.X * speed
		a.Velocity.Z = a.Dodge.Travel.Z * speed
		is_jump, is_pole_active = false, false

	} else if is_charging == true {

		a.Velocity.X = a.ChargeDir.X * GargChargeSpeed
		a.Velocity.Z = a.ChargeDir.Z * GargChargeSpeed

	} else {

		control := float32(1)
		if a.Grounded == false {
			control = p.AirControl
		}
		target := wish.Scale(p.MoveSpeed)
		delta_v := target.Sub(maths.V3(a.Velocity.X, 0, a.Velocity.Z))
		max_delta := p.Acceleration * control * dt
		if delta_v.Length() > max_delta && max_delta > 0 {
			delta_v = delta_v.Normalize().Scale(max_delta)
		}
		a.Velocity.X += delta_v.X
		a.Velocity.Z += delta_v.Z
		if wish.LengthSquared() == 0 && a.Grounded {

			friction := float32(math.Pow(0.0005, float64(dt)))
			if a.Charge == ChargeWindup || a.Charge == ChargeRecover {
				friction = float32(math.Pow(0.0000001, float64(dt)))
			}
			a.Velocity.X *= friction
			a.Velocity.Z *= friction

		}

	}
	if is_pole_active == true {

		if climb > 1 {
			climb = 1
		}
		if climb < -1 {
			climb = -1
		}
		a.Velocity.Y = climb * PoleClimbSpeed
		if climb == 0 {
			a.Velocity.Y = 0
		}

	} else {

		a.Velocity.Y -= p.Gravity * dt
		if a.SpecialActive == true {
			is_jump = a.BounceTime >= PogoContactTime || a.BoostBuffer > 0
		}
		if a.Grounded && is_jump && p.JumpSpeed > 0 && is_charging == false {
			// Leaving a moving platform inherits its full velocity vector.
			if a.SupportVelocity.LengthSquared() > 0 {

				a.Momentum = a.Momentum.Add(a.SupportVelocity)
				a.SupportVelocity = maths.Vec3{}
				a.momentumClamp()

			}
			a.Velocity.Y = p.JumpSpeed
			a.Boosted = a.SpecialActive && a.BoostBuffer > 0
			if a.Boosted == true {

				// Account for the first full-speed tick of semi-implicit gravity.
				half_step := p.Gravity * dt * .5
				a.Velocity.Y = (p.JumpSpeed+half_step)*float32(math.Sqrt(3)) - half_step

			}
			a.BounceTime, a.BoostBuffer = 0, 0
			a.Grounded = false

		}

	}
	// Inherited momentum decays gradually instead of being overwritten by
	// movement control, so elevator launches stay physical but controllable.
	if p.AirDrag > 0 || p.GroundFriction > 0 {
		if a.Grounded == true {

			speed := a.Momentum.Length()
			if speed > 0 {

				next := speed - p.GroundFriction*dt
				if next <= 0 {
					a.Momentum = maths.Vec3{}
				} else {
					a.Momentum = a.Momentum.Scale(next / speed)
				}

			}
			// Preserve previously accumulated horizontal speed while grounded
			// so the friction above is the single throttle.
		} else if p.AirDrag > 0 && a.Momentum.LengthSquared() > 0 {
			a.Momentum = a.Momentum.Scale(float32(math.Exp(-float64(p.AirDrag * dt))))
		}
	}
	total_move := a.Velocity.Add(a.Momentum).Scale(dt)
	capsule := profileCapsule(p, a.Position)
	collided := false
	if world != nil {

		before := capsule.A
		capsule, collided = world.MoveCapsule(capsule, total_move)
		if collided == true {
			// Cancel momentum into a blocked direction using the actual
			// displacement so wall impacts do not keep stale velocity.
			actual := capsule.A.Sub(before)
			if dt > 0 {
				actual = actual.Scale(1 / dt)
			}
			ex := actual.X - a.Velocity.X
			ez := actual.Z - a.Velocity.Z
			if (total_move.X > 0 && actual.X < total_move.X-0.001) || (total_move.X < 0 && actual.X > total_move.X+0.001) {

				a.Velocity.X, a.Momentum.X = 0, 0
				_ = ex

			}
			if (total_move.Z > 0 && actual.Z < total_move.Z-0.001) || (total_move.Z < 0 && actual.Z > total_move.Z+0.001) {

				a.Velocity.Z, a.Momentum.Z = 0, 0
				_ = ez

			}
			if total_move.Y > 0 && actual.Y < total_move.Y-0.001 {
				a.Velocity.Y, a.Momentum.Y = 0, 0
			}

		}

	} else {
		capsule = capsule.Translated(total_move)
	}
	a.Position = capsule.A.Sub(maths.V3(0, p.Radius, 0))
	a.Grounded = groundCheckWorld(world, a, capsule, p)
	if is_pole_active && climb > 0 {
		a.Grounded = false
	}
	if a.Grounded && a.Velocity.Y <= 0 {

		a.Velocity.Y = 0
		if a.Momentum.Y < 0 {
			a.Momentum.Y = 0
		}

	}
	return collided && is_charging && chargeBlockedByStaticWorld(world, a, p, dt)

}
