package runtime

import "fmt"
import "time"

// Runtime separates fixed-step simulation updates from variable-rate
// presentation frames and manages scene transitions.
type Runtime struct {
	Config      Config
	Driver      Driver
	scene       Scene
	next        Scene
	entered     bool
	frame_count int
	wall_clock  *time.Time
	stopped     bool
}

// NewRuntime creates a runtime with the supplied config and driver.
func NewRuntime(config Config, driver Driver) *Runtime {

	if config.FixedStep <= 0 {

		config.FixedStep = 1.0 / 120.0
	}

	if config.MaxFrameTime <= 0 {

		config.MaxFrameTime = 0.1
	}

	if config.MaxSteps <= 0 {

		config.MaxSteps = 12
	}

	return &Runtime{Config: config, Driver: driver}

}

// SetScene schedules a scene change at the next safe frame boundary.
func (r *Runtime) SetScene(scene Scene) {

	if r == nil {

		return
	}

	r.next = scene

}

// Stop requests the loop to exit cleanly after the current frame.
func (r *Runtime) Stop() {

	if r == nil {

		return
	}

	r.stopped = true

}

// Scene returns the active scene.
func (r *Runtime) Scene() Scene {

	if r == nil {

		return nil
	}

	return r.scene

}

// FrameCount returns the number of rendered frames.
func (r *Runtime) FrameCount() int {

	if r == nil {

		return 0
	}

	return r.frame_count

}

// Run executes the update/render loop until the driver reports quit, a frame
// limit is reached, or a scene fails.
func (r *Runtime) Run() error {

	if r == nil {

		return fmt.Errorf("runtime.Runtime.Run: RUNTIME: nil runtime")
	}

	if err := r.activatePendingScene(); err == nil {
		if r.scene == nil {
			return fmt.Errorf("runtime.Runtime.Run: RUNTIME: no scene configured")
		} else {

			accumulator := float64(0)
			now := time.Now()
			r.wall_clock = &now
			for {

				if r.Driver != nil {

					quit, err := r.Driver.Poll()
					if err == nil {
						if quit == true {
							return r.shutdown()
						}
					} else {
						return err
					}

				}

				if err := r.activatePendingScene(); err == nil {

					current := time.Now()
					frame_seconds := current.Sub(now).Seconds()
					now = current
					if frame_seconds <= 0 {

						frame_seconds = float64(r.Config.FixedStep)
					}

					frame_dt := float32(frame_seconds)
					if frame_dt > r.Config.MaxFrameTime {

						frame_dt = r.Config.MaxFrameTime
					}

					accumulator += float64(frame_dt)
					steps := 0
					for accumulator >= float64(r.Config.FixedStep) && steps < r.Config.MaxSteps {

						if err := r.scene.Step(r.Config.FixedStep); err == nil {

							accumulator -= float64(r.Config.FixedStep)
							steps++

						} else {
							return err
						}

					}

					if accumulator > float64(r.Config.FixedStep)*float64(r.Config.MaxSteps) {

						accumulator = 0
					}

					if r.stopped == false {

						alpha := float32(accumulator / float64(r.Config.FixedStep))
						if alpha < 0 {

							alpha = 0
						}

						if alpha > 1 {

							alpha = 1
						}

						if err := r.scene.Render(alpha, frame_dt); err == nil {

							if r.Driver != nil {

								if err := r.Driver.Present(); err != nil {

									return err
								}
							}

							r.frame_count++
							if r.stopped == true {
								return r.shutdown()
							} else if r.Config.Frames > 0 && r.frame_count >= r.Config.Frames {
								return r.shutdown()
							} else {
								if r.Config.FrameLimit > 0 && r.Driver != nil {

									elapsed := time.Since(now)
									if elapsed < r.Config.FrameLimit {

										r.Driver.Sleep(r.Config.FrameLimit - elapsed)
									}

								}
							}

						} else {
							return err
						}

					} else {
						return r.shutdown()
					}

				} else {
					return err
				}

			}

		}
	} else {
		return err
	}

}

// activatePendingScene exits the old scene and enters the scheduled one.
func (r *Runtime) activatePendingScene() error {

	if r.next != nil {

		next_scene := r.next
		r.next = nil
		if r.scene != nil {

			if err := r.scene.Exit(); err != nil {

				return fmt.Errorf("runtime.Runtime.ActivatePendingScene: RUNTIME: exit scene %q: %w", r.scene.Name(), err)
			}
		}

		r.scene = next_scene
		if err := next_scene.Enter(r); err == nil {

			r.entered = true
			return nil

		} else {
			return fmt.Errorf("runtime.Runtime.ActivatePendingScene: RUNTIME: enter scene %q: %w", next_scene.Name(), err)
		}

	} else {
		return nil
	}

}

// shutdown exits the active scene.
func (r *Runtime) shutdown() error {

	if r.scene != nil && r.entered == true {

		r.entered = false
		if err := r.scene.Exit(); err != nil {

			return fmt.Errorf("runtime.Runtime.Shutdown: RUNTIME: exit scene %q: %w", r.scene.Name(), err)
		}

	}

	return nil

}
