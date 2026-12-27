package runtime

import "time"

// SceneFuncs adapts callbacks into a Scene implementation for small or
// closure-based scenes.
type SceneFuncs struct {
	NameValue  string
	EnterFunc  func(runtime *Runtime) error
	ExitFunc   func() error
	StepFunc   func(dt float32) error
	RenderFunc func(alpha float32, frame_dt float32) error
}

// Name returns the scene name.
func (s *SceneFuncs) Name() string {
	return s.NameValue
}

// Enter invokes the enter callback.
func (s *SceneFuncs) Enter(runtime *Runtime) error {
	if s.EnterFunc == nil {

		return nil
	}

	return s.EnterFunc(runtime)
}

// Exit invokes the exit callback.
func (s *SceneFuncs) Exit() error {
	if s.ExitFunc == nil {

		return nil
	}

	return s.ExitFunc()
}

// Step invokes the fixed-step callback.
func (s *SceneFuncs) Step(dt float32) error {
	if s.StepFunc == nil {

		return nil
	}

	return s.StepFunc(dt)
}

// Render invokes the render callback.
func (s *SceneFuncs) Render(alpha float32, frame_dt float32) error {
	if s.RenderFunc == nil {

		return nil
	}

	return s.RenderFunc(alpha, frame_dt)
}

// DriverFuncs adapts callbacks into a Driver implementation.
type DriverFuncs struct {
	PollFunc    func() (bool, error)
	PresentFunc func() error
	SleepFunc   func(duration time.Duration)
}

// Poll invokes the poll callback.
func (d *DriverFuncs) Poll() (bool, error) {
	if d.PollFunc == nil {

		return false, nil
	}

	return d.PollFunc()
}

// Present invokes the present callback.
func (d *DriverFuncs) Present() error {
	if d.PresentFunc == nil {

		return nil
	}

	return d.PresentFunc()
}

// Sleep invokes the pacing callback.
func (d *DriverFuncs) Sleep(duration time.Duration) {
	if d.SleepFunc == nil {

		return
	}

	d.SleepFunc(duration)
}
