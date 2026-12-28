package arena

import "gokeen/levels"

const keenReadDelay = 10

// fold is shared by the entry and exit clips, so even a half-finished sit
// can be reversed without snapping to a seated pose.
type keenReading struct {
	state               string
	idle, fold, elapsed float32
	input               bool
	yaw, pitch          float32
}

func (r *keenReading) advance(dt float32, is_active bool, sit, stand float32) {

	if is_active || r.input {

		r.idle = 0
		if r.fold > 0 {
			r.state = levels.StateStand
		}

	} else if r.state == "" {

		r.idle += dt
		if r.idle >= keenReadDelay {
			r.state = levels.StateSit
		}

	}
	r.input = false
	switch r.state {

	case levels.StateSit:
		r.fold = min(1, r.fold+dt/sit)
		if r.fold == 1 {
			r.state = levels.StateThink
		}

	case levels.StateThink:
		r.elapsed += dt

	case levels.StateStand:
		r.fold = max(0, r.fold-dt/stand)
		if r.fold == 0 {
			r.state, r.elapsed = "", 0
		}

	}

}
