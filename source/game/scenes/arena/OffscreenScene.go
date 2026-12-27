package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"
import "fmt"

// OffscreenScene drives a level scene with a fixed camera for headless capture.
type OffscreenScene struct {
	scene *arenaLevelSession
}

// NewOffscreenScene creates a level scene suitable for headless rendering.
func NewOffscreenScene(host Host, level *levels.Level) (*OffscreenScene, error) {

	scene, err := newLevelSession(host, level, []session.PlayerConfig{{Name: "Showcase", Team: session.TeamKeen}}, nil, "")
	if err == nil {

		scene.external_driver = true
		scene.loop = nil
		return &OffscreenScene{scene: scene}, nil

	} else {
		return nil, fmt.Errorf("arena.NewOffscreenScene: %w", err)
	}

}

// Step advances one fixed simulation tick.
func (o *OffscreenScene) Step(dt float32) error {

	if o != nil && o.scene != nil {
		return o.scene.Step(dt)
	} else {
		return fmt.Errorf("arena.OffscreenScene.Step: Nil scene")
	}

}

// Render draws one frame with the current fixed camera.
func (o *OffscreenScene) Render(alpha, dt float32) error {

	if o != nil && o.scene != nil {
		return o.scene.Render(alpha, dt)
	} else {
		return fmt.Errorf("arena.OffscreenScene.Render: Nil scene")
	}

}

// SetCamera points the headless renderer at target from eye with fov_radians.
func (o *OffscreenScene) SetCamera(eye, target maths.Vec3, fov_radians float32) {

	if o != nil && o.scene != nil {
		o.scene.inspect = &InspectCamera{Eye: eye, Target: target, FOV: fov_radians}
	}

}
