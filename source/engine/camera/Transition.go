package camera

import "math"

// Transition holds a timed interpolation between two camera states.
type Transition struct {
	From     State
	To       State
	Elapsed  float32
	Duration float32
	Easing   string
}

// Sample returns the state at the current transition progress.
func (t *Transition) Sample() State {

	if t == nil {

		return DefaultState()
	}

	if t.Duration > 0 {

		raw := t.Elapsed / t.Duration
		if raw < 0 {

			raw = 0
		}

		if raw > 1 {

			raw = 1
		}

		progress := t.applyEasing(raw)
		return t.From.Lerp(t.To, progress)

	} else {
		return t.To
	}

}

// applyEasing maps linear progress through a named easing curve.
func (t *Transition) applyEasing(progress float32) float32 {
	switch t.Easing {

	case "ease_in":
		return progress * progress

	case "ease_out":
		inverted := 1 - progress
		return 1 - inverted*inverted

	case "smoothstep", "":
		return progress * progress * (3 - 2*progress)

	default:
		return float32(math.Max(0, math.Min(1, float64(progress))))

	}
}
