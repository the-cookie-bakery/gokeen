package runtime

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

	if s.EnterFunc != nil {
		return s.EnterFunc(runtime)
	} else {
		return nil
	}

}

// Exit invokes the exit callback.
func (s *SceneFuncs) Exit() error {

	if s.ExitFunc != nil {
		return s.ExitFunc()
	} else {
		return nil
	}

}

// Step invokes the fixed-step callback.
func (s *SceneFuncs) Step(dt float32) error {

	if s.StepFunc != nil {
		return s.StepFunc(dt)
	} else {
		return nil
	}

}

// Render invokes the render callback.
func (s *SceneFuncs) Render(alpha float32, frame_dt float32) error {

	if s.RenderFunc != nil {
		return s.RenderFunc(alpha, frame_dt)
	} else {
		return nil
	}

}
