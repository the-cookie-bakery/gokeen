package session

import maths "gokeen/engine/mathematics"
import "math"

const (
	DodgeForward uint8 = iota
	DodgeBackward
	DodgeLeft
	DodgeRight
)

// DodgeState is replayed by the predictor. Travel stays in world space even
// when the player aims elsewhere; Direction selects the body-relative clip.
type DodgeState struct {
	Travel    maths.Vec3
	Remaining float32
	Cooldown  float32
	Direction uint8
	Held      bool
}

func (d *DodgeState) update(cmd Command, wish maths.Vec3, p Profile, can_start bool, dt float32) {

	d.Remaining = max(0, d.Remaining-dt)
	d.Cooldown = max(0, d.Cooldown-dt)
	if d.Remaining < .00001 {
		d.Remaining = 0
	}
	if cmd.Dodge == false {
		d.Held = false
	} else if d.Held == false && wish.LengthSquared() > .0001 {

		// Either order of the chord works. Consume failed attempts as well,
		// so holding Alt never queues another roll on landing or cooldown.
		d.Held = true
		if p.DodgeDuration > 0 && can_start && d.Cooldown <= .00001 {

			d.Travel = wish.Normalize()
			d.Remaining = p.DodgeDuration
			d.Cooldown = p.DodgeDuration + p.DodgeCooldown
			switch {

			case math.Abs(float64(cmd.Strafe)) > math.Abs(float64(cmd.Forward)):
				if cmd.Strafe < 0 {
					d.Direction = DodgeLeft
				} else {
					d.Direction = DodgeRight
				}

			case cmd.Forward < 0:
				d.Direction = DodgeBackward

			default:
				d.Direction = DodgeForward

			}

		}

	}

}

// Integrate a half-sine velocity curve over this tick. Displacement totals
// exactly DodgeDistance on open ground, regardless of prediction step size.
func (d DodgeState) speed(p Profile, dt float32) float32 {

	start := math.Pi * float64(1-d.Remaining/p.DodgeDuration)
	end := math.Pi * float64(1-max(0, d.Remaining-dt)/p.DodgeDuration)
	return p.DodgeDistance * .5 * float32(math.Cos(start)-math.Cos(end)) / dt

}
