package runtime

import "testing"
import "time"

type fakeDriver struct {
	frames    int
	presented int
}

func (d *fakeDriver) Poll() (bool, error) { return false, nil }

func (d *fakeDriver) Present() error {

	d.presented++
	return nil

}

func (d *fakeDriver) Sleep(duration time.Duration) {
	time.Sleep(duration)
}

type fakeScene struct {
	steps   int
	renders int
	entered bool
	exited  bool
}

func (s *fakeScene) Name() string { return "fake" }

func (s *fakeScene) Enter(runtime *Runtime) error {

	s.entered = true
	return nil

}

func (s *fakeScene) Exit() error {

	s.exited = true
	return nil

}

func (s *fakeScene) Step(dt float32) error {

	s.steps++
	return nil

}

func (s *fakeScene) Render(alpha float32, frame_dt float32) error {

	s.renders++
	return nil

}

func TestRuntime_RunsStepsAndFrames(t *testing.T) {

	driver := &fakeDriver{}
	config := DefaultConfig()
	config.FixedStep = 1.0 / 1000.0
	config.FrameLimit = 2 * time.Millisecond
	config.Frames = 3
	runtime := NewRuntime(config, driver)
	scene := &fakeScene{}
	runtime.SetScene(scene)
	if err := runtime.Run(); err != nil {
		t.Fatal(err)
	}
	if scene.entered == false || scene.exited == false {
		t.Fatal("scene lifecycle did not run")
	}
	if scene.renders != 3 || driver.presented != 3 {
		t.Fatalf("renders=%d presented=%d", scene.renders, driver.presented)
	}
	if scene.steps < 3 {
		t.Fatalf("expected fixed steps, got %d", scene.steps)
	}

}

func TestRuntime_SceneSwitchSmoke(t *testing.T) {

	config := DefaultConfig()
	config.FixedStep = 1.0 / 1000.0
	config.FrameLimit = time.Millisecond
	config.Frames = 2
	var runtime_loop *Runtime
	var second_scene *fakeScene
	polled := 0
	driver := &DriverFuncs{
		PollFunc: func() (bool, error) {

			polled++
			if polled == 1 {

				runtime_loop.SetScene(second_scene)
			}

			return false, nil

		},
		PresentFunc: func() error { return nil },
		SleepFunc:   func(duration time.Duration) {},
	}
	runtime_loop = NewRuntime(config, driver)
	first_scene := &fakeScene{}
	second_scene = &fakeScene{}
	runtime_loop.SetScene(first_scene)
	if err := runtime_loop.Run(); err != nil {

		t.Fatal(err)
	}

	if first_scene.entered == false || first_scene.exited == false {

		t.Fatal("first scene did not complete enter/exit lifecycle")
	}

	if second_scene.entered == false || second_scene.exited == false {

		t.Fatal("second scene did not complete enter/exit lifecycle")
	}

	if second_scene.renders != 2 {

		t.Fatalf("second scene renders = %d, want 2", second_scene.renders)
	}

}
