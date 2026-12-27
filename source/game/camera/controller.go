package camera

import enginecamera "gokeen/engine/camera"
import maths "gokeen/engine/mathematics"
import "math"

// Controller switches between camera rigs and applies scripted camera
// transitions. It runs in the presentation phase of the runtime loop.
type Controller struct {
	rigs             map[enginecamera.Mode]enginecamera.Rig
	mode             enginecamera.Mode
	director         *enginecamera.Director
	default_duration float32
	last_state       enginecamera.State
	field_of_view    float32
	projection_kind  enginecamera.ProjectionKind
	ortho_height     float32
	shake_amplitude  float32
	shake_time       float32
	follow_id        string
	follow_offset    maths.Vec3
	follow_look      maths.Vec3
	target_resolver  func(source_id string) (maths.Vec3, bool)
}

// NewController creates a camera controller using the supplied rigs.
func NewController(initial enginecamera.Mode, rigs ...enginecamera.Rig) *Controller {
	registry := make(map[enginecamera.Mode]enginecamera.Rig)
	var initial_rig enginecamera.Rig
	for _, rig := range rigs {
		if rig == nil {

			continue
		}

		registry[rig.Mode()] = rig
		if rig.Mode() == initial {

			initial_rig = rig
		}
	}

	if initial_rig == nil {

		for mode, rig := range registry {

			initial = mode
			initial_rig = rig
			break
		}
	}

	initial_state := enginecamera.DefaultState()
	if initial_rig != nil {

		initial_state = initial_rig.Sample(0)
	}

	return &Controller{
		rigs:             registry,
		mode:             initial,
		director:         enginecamera.NewDirector(initial_state, initial),
		default_duration: 0.35,
		last_state:       initial_state,
	}
}

// Mode returns the active camera mode.
func (c *Controller) Mode() enginecamera.Mode {
	if c == nil {

		return enginecamera.ModeFirstPerson
	}

	return c.mode
}

// SetDefaultDuration sets the blend duration used for mode toggles.
func (c *Controller) SetDefaultDuration(seconds float32) {
	if c == nil {

		return
	}

	c.default_duration = seconds
}

// SetRig replaces or adds a camera rig.
func (c *Controller) SetRig(rig enginecamera.Rig) {
	if c == nil || rig == nil {

		return
	}

	c.rigs[rig.Mode()] = rig
}

// Toggle switches between first-person and third-person when both rigs exist.
func (c *Controller) Toggle(duration float32) bool {
	if c == nil {

		return false
	}

	next := enginecamera.ModeThirdPerson
	if c.mode == enginecamera.ModeThirdPerson {

		next = enginecamera.ModeFirstPerson
	}

	return c.SetMode(next, duration)
}

// SetMode blends to another camera rig. A non-positive duration uses the
// controller default.
func (c *Controller) SetMode(mode enginecamera.Mode, duration float32) bool {
	if c == nil {

		return false
	}

	rig, ok := c.rigs[mode]
	if ok == false || mode == c.mode {

		return false
	}

	if duration <= 0 {

		duration = c.default_duration
	}

	from := c.director.State()
	to := rig.Sample(0)
	if duration <= 0 {

		c.director.Apply(enginecamera.Request{Kind: enginecamera.RequestCut, Mode: mode, State: to})
	} else {

		c.director.Apply(enginecamera.Request{Kind: enginecamera.RequestBlend, Mode: mode, State: to, Duration: duration, Easing: "smoothstep"})
	}

	c.mode = mode
	_ = from
	return true
}

// ApplyRequest executes a script-requested camera cut, blend, mode change, or
// projection change. Requests without a meaningful state derive one from the
// selected rig.
func (c *Controller) ApplyRequest(request enginecamera.Request) {
	if c == nil {

		return
	}

	target_mode := request.Mode
	if target_mode == "" {

		target_mode = c.mode
	}

	rig, has_rig := c.rigs[target_mode]
	state := request.State
	if request.FollowTarget != "" && c.target_resolver != nil {

		if position, ok := c.target_resolver(request.FollowTarget); ok == true {

			look := request.FollowLook
			if look == (maths.Vec3{}) {

				look = maths.V3(0, 0, -1)
			}
			state = enginecamera.DefaultState()
			state.Eye = position.Add(request.FollowOffset)
			state.Target = position.Add(look)
		}
	} else if stateIsZero(state) == true && has_rig == true {

		state = rig.Sample(0)
	}

	if request.Kind == "" {

		if request.Duration > 0 {

			request.Kind = enginecamera.RequestBlend
		} else {

			request.Kind = enginecamera.RequestCut
		}
	}

	if request.FieldOfView > 0 {

		c.field_of_view = request.FieldOfView
	}

	if request.Projection != "" {

		c.projection_kind = request.Projection
	}

	if request.OrthoHeight > 0 {

		c.ortho_height = request.OrthoHeight
	}

	state = c.applyOverrides(state)

	if request.FollowTarget != "" {

		c.follow_id = request.FollowTarget
		c.follow_offset = request.FollowOffset
		c.follow_look = request.FollowLook
	} else if request.Mode != "" || stateIsZero(request.State) == false {

		c.follow_id = ""
	}

	request.State = state
	request.Mode = target_mode
	c.mode = target_mode
	if request.Shake > 0 {

		c.AddShake(request.Shake)
	}

	c.director.Apply(request)
}

// Update advances transitions and refreshes the active rig when not blending.
func (c *Controller) Update(dt float32) {
	if c == nil {

		return
	}

	c.director.Update(dt)
	if c.follow_id != "" && c.target_resolver != nil && c.director.Blending() == false {

		if position, ok := c.target_resolver(c.follow_id); ok == true {

			look := c.follow_look
			if look == (maths.Vec3{}) {

				look = maths.V3(0, 0, -1)
			}
			state := enginecamera.DefaultState()
			state.Eye = position.Add(c.follow_offset)
			state.Target = position.Add(look)
			c.director.SetState(c.applyOverrides(state))
		}
	} else if c.follow_id == "" {

		rig, ok := c.rigs[c.mode]
		if ok == true && c.director.Blending() == false {

			c.director.SetState(c.applyOverrides(rig.Sample(0)))
		}
	}

	c.last_state = c.applyShake(c.director.State(), dt)
}

// Sample updates the camera and returns the current presentation state.
func (c *Controller) Sample(dt float32) enginecamera.State {
	c.Update(dt)
	if c == nil {

		return enginecamera.State{}
	}

	return c.last_state
}

// SetTargetResolver installs the lookup used by camera_follow targets.
func (c *Controller) SetTargetResolver(resolver func(source_id string) (maths.Vec3, bool)) {
	if c == nil {

		return
	}

	c.target_resolver = resolver
}

// AddShake adds camera shake amplitude that decays over time.
func (c *Controller) AddShake(amplitude float32) {
	if c == nil || amplitude <= 0 {

		return
	}

	c.shake_amplitude += amplitude
}

// applyShake adds deterministic decaying camera shake to a state.
func (c *Controller) applyShake(state enginecamera.State, dt float32) enginecamera.State {
	if c.shake_amplitude > 0 {

		c.shake_time += dt
		decay := c.shake_amplitude * float32(1-math.Exp(-float64(dt*7)))
		c.shake_amplitude -= decay
		if c.shake_amplitude < 0.001 {

			c.shake_amplitude = 0
		}

		offset := maths.V3(
			float32(math.Sin(float64(c.shake_time*47)))*c.shake_amplitude,
			float32(math.Cos(float64(c.shake_time*61)))*c.shake_amplitude*0.75,
			0,
		)
		state.Eye = state.Eye.Add(offset)
		state.Target = state.Target.Add(offset)
	}

	return state
}

// State returns the last sampled camera state.
func (c *Controller) State() enginecamera.State {
	if c == nil {

		return enginecamera.State{}
	}

	return c.last_state
}

// stateIsZero reports whether state has no usable target pose.
func stateIsZero(state enginecamera.State) bool {
	return state.Eye == (maths.Vec3{}) && state.Target == (maths.Vec3{})
}

// applyOverrides applies persistent scripted projection overrides.
func (c *Controller) applyOverrides(state enginecamera.State) enginecamera.State {
	if c.field_of_view > 0 {

		state.Projection.FieldOfView = c.field_of_view
	}

	if c.projection_kind != "" {

		state.Projection.Kind = c.projection_kind
	}

	if c.ortho_height > 0 {

		state.Projection.OrthoHeight = c.ortho_height
	}

	return state
}
