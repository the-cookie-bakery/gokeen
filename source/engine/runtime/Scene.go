package runtime

// Scene is one application state (menu, game play, editor, playtest). Step is
// called only for fixed simulation updates; Render is called once per frame
// with the interpolation alpha and must not mutate authoritative simulation
// state.
type Scene interface {
	Name() string

	Enter(runtime *Runtime) error

	Exit() error

	Step(dt float32) error

	Render(alpha float32, frame_dt float32) error
}
