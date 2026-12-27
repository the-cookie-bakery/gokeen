package arena

import (
	engcamera "gokeen/engine/camera"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/physics"
	gamecamera "gokeen/game/camera"
	"gokeen/game/components"
	"gokeen/game/modes"
	"gokeen/game/session"
	"gokeen/levels"
)

// CameraRig owns first-person/third-person rigs and the camera controller for
// an arena level.
type CameraRig struct {
	First      *gamecamera.FirstPersonRig
	Third      *gamecamera.ThirdPersonRig
	Controller *gamecamera.Controller
}

// InitialCameraMode resolves the level/mode default camera mode.
func InitialCameraMode(level *levels.Level) engcamera.Mode {
	if level != nil {
		desired := modes.BuiltinRegistry().Resolve(level.EffectiveMode()).DefaultViewMode(level)
		if desired == levels.ViewThirdPerson {
			return engcamera.ModeThirdPerson
		}
	}
	return engcamera.ModeFirstPerson
}

// NewCamera creates the reusable camera rig setup for a level.
func NewCamera(level *levels.Level, world physics.Space, sim *session.Session, initial engcamera.Mode) *CameraRig {
	first := &gamecamera.FirstPersonRig{FOV: 75 * maths.DegToRad}
	third := &gamecamera.ThirdPersonRig{Distance: 6, Height: 1.6, Shoulder: 0.8, FOV: 75 * maths.DegToRad, Space: world}
	controller := gamecamera.NewController(initial, first, third)
	controller.SetTargetResolver(func(source_id string) (maths.Vec3, bool) {
		if sim == nil || sim.LevelWorld() == nil || sim.LevelWorld().Builder == nil {
			return maths.Vec3{}, false
		}
		entity_id, ok := sim.LevelWorld().Builder.ResolveID(source_id)
		if !ok {
			return maths.Vec3{}, false
		}
		transform, found := sim.ECS().Get[components.Transform](entity_id)
		if !found {
			return maths.Vec3{}, false
		}
		return transform.Value.Position, true
	})
	return &CameraRig{First: first, Third: third, Controller: controller}
}

// UpdateTargets updates first/third-person rig poses from the local human.
func (c *CameraRig) UpdateTargets(human *session.Actor, yaw, pitch float32) {
	if c == nil {
		return
	}
	if human != nil {
		c.First.SetPose(human.Eye(), yaw, pitch)
		center := human.Position.Add(maths.V3(0, human.Profile().Height*0.5, 0))
		c.Third.SetTarget(center, yaw, pitch)
	}
}

// Toggle switches camera perspective with a timed transition.
func (c *CameraRig) Toggle(seconds float32) bool {
	if c == nil {
		return false
	}
	return c.Controller.Toggle(seconds)
}

// Mode returns the active camera mode.
func (c *CameraRig) Mode() engcamera.Mode {
	if c == nil {
		return engcamera.ModeFirstPerson
	}
	return c.Controller.Mode()
}
