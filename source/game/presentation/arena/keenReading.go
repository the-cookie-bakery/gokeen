package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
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

// NoteKeenInput also catches movement against walls and short taps that
// never produce a visible change in velocity.
func (v *Visual) NoteKeenInput(cmd session.Command) {
	if v != nil && (cmd.Forward != 0 || cmd.Strafe != 0 || cmd.Climb != 0 || cmd.Jump || cmd.Fire || cmd.Reload) {
		v.reading.input = true
	}
}

func (r *keenReading) advance(dt float32, active bool, sit, stand float32) {
	if active || r.input {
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

// KeenGunWeight also drives the first-person viewmodel during holster/draw.
func (v *Visual) KeenGunWeight() float32 {
	if v == nil {
		return 1
	}
	return 1 - animations.SmoothStep(v.reading.fold/.22)
}

func (v *Visual) blendReading(local []maths.Transform, speed, dt float32) []maths.Transform {
	r, a := &v.reading, v.actor
	sit, stand := v.keen.ClipDuration(levels.StateSit), v.keen.ClipDuration(levels.StateStand)
	if sit <= 0 || stand <= 0 {
		return local
	}
	active := speed > .1 || a.Reloading || a.FireCooldown > 0 || r.yaw != a.Yaw || r.pitch != a.Pitch
	r.yaw, r.pitch = a.Yaw, a.Pitch
	// A shot, hit or jump needs its active pose immediately.
	if !a.Grounded || v.fireTtl > 0 || v.hitTtl > 0 {
		*r = keenReading{yaw: a.Yaw, pitch: a.Pitch}
		return local
	}
	r.advance(dt, active, sit, stand)
	if r.state == "" {
		return local
	}
	seconds := r.elapsed
	switch r.state {
	case levels.StateSit:
		seconds = r.fold * sit
	case levels.StateStand:
		seconds = (1 - r.fold) * stand
	}
	pose := v.keen.SampleClip(r.state, seconds)
	if r.state == levels.StateStand && r.elapsed > 0 && r.fold > .8 {
		// Blend out the exact head/page pose that was interrupted.
		pose = animations.BlendLocal(pose, v.keen.SampleClip(levels.StateThink, r.elapsed), animations.SmoothStep((r.fold-.8)/.2))
	}
	weight := animations.SmoothStep(r.fold / .28)
	if weight == 1 {
		return pose
	}
	return animations.BlendLocal(local, pose, weight)
}
