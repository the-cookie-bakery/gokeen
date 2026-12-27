package camera

// Director owns the active camera state and any timed transition. It runs on
// the presentation side of the loop and never mutates simulation state.
type Director struct {
	state      State
	mode       Mode
	transition *Transition
	revision   uint64
}

// NewDirector creates a director positioned at the supplied state.
func NewDirector(initial State, mode Mode) *Director {

	if mode == "" {

		mode = ModeFirstPerson
	}

	return &Director{state: initial, mode: mode}

}

// State returns the current interpolated camera state.
func (d *Director) State() State {

	if d == nil {

		return DefaultState()
	}

	if d.transition == nil {
		return d.state
	} else {
		return d.transition.Sample()
	}

}

// Mode returns the active camera mode.
func (d *Director) Mode() Mode {

	if d == nil {

		return ModeFirstPerson
	}

	return d.mode

}

// Revision increments whenever a camera request is accepted. Scenes can use
// it to detect external scripted camera changes.
func (d *Director) Revision() uint64 {

	if d == nil {

		return 0
	}

	return d.revision

}

// Apply executes a cut or starts a timed blend. A blend with a non-positive
// duration becomes a cut.
func (d *Director) Apply(request Request) {

	if d == nil {

		return
	}

	d.revision++
	if request.Mode != "" {

		d.mode = request.Mode
	}

	if request.Kind != RequestBlend || request.Duration <= 0 {

		d.state = request.State
		d.transition = nil
		return

	}

	from := d.State()
	d.transition = &Transition{
		From:     from,
		To:       request.State,
		Duration: request.Duration,
		Easing:   request.Easing,
	}

}

// SetState replaces the active state immediately without changing the mode.
func (d *Director) SetState(state State) {

	if d == nil {

		return
	}

	d.state = state
	d.transition = nil

}

// Update advances an active transition using presentation dt.
func (d *Director) Update(dt float32) {

	if d == nil || d.transition == nil {

		return
	}

	d.transition.Elapsed += dt
	if d.transition.Elapsed >= d.transition.Duration {

		d.state = d.transition.To
		d.transition = nil

	}

}

// Blending reports whether a transition is currently active.
func (d *Director) Blending() bool {

	if d == nil {

		return false
	}

	return d.transition != nil

}
