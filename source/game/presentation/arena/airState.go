package arena

import "gokeen/levels"

// airState starts recovery only on actual airborne-to-ground transitions.
func (v *Visual) airState(dt, duration float32) string {
	if !v.actor.Grounded {
		v.airTime += dt
		v.landTTL = 0
		return levels.StateJump
	}
	if v.airTime > 0 {
		v.airTime = 0
		v.landTTL = duration
	}
	if v.landTTL > 0 {
		v.landTTL -= dt
	}
	if v.landTTL > 0 {
		return levels.StateLand
	}
	return ""
}
