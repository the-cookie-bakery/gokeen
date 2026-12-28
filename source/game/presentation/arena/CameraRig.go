package arena

import engcamera "gokeen/engine/camera"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import gamecamera "gokeen/game/camera"
import "gokeen/game/components"
import "gokeen/game/session"
import "gokeen/levels"
import "math"

// CameraRig owns first-person/third-person rigs and the camera controller for
// an arena level.
type CameraRig struct {
	First      *gamecamera.FirstPersonRig
	Third      *gamecamera.ThirdPersonRig
	Controller *gamecamera.Controller
}

// NewCamera creates the reusable camera rig setup for a level.
func NewCamera(level *levels.Level, world physics.Space, sim *session.Session, initial engcamera.Mode) *CameraRig {

	first := &gamecamera.FirstPersonRig{FOV: 75 * maths.DegToRad}
	third := &gamecamera.ThirdPersonRig{Distance: 4.5, Height: 0.9, Shoulder: 0.5, FOV: 75 * maths.DegToRad, Space: world}
	controller := gamecamera.NewController(initial, first, third)
	controller.SetTargetResolver(func(source_id string) (maths.Vec3, bool) {

		if (sim == nil || sim.LevelWorld() == nil || sim.LevelWorld().Builder == nil) == false {

			entity_id, ok := sim.LevelWorld().Builder.ResolveID(source_id)
			if ok == true {

				transform, found := sim.ECS().Get[components.Transform](entity_id)
				if found == true {
					return transform.Value.Position, true
				} else {
					return maths.Vec3{}, false
				}

			} else {
				return maths.Vec3{}, false
			}

		} else {
			return maths.Vec3{}, false
		}

	})
	return &CameraRig{First: first, Third: third, Controller: controller}

}

// UpdateTargets updates first/third-person rig poses from the local human.
func (c *CameraRig) UpdateTargets(human *session.Actor, yaw, pitch float32) {

	if c == nil {
		return
	}
	if human != nil {

		eye := human.Eye()
		if human.Alive && human.Dodge.Remaining > 0 {

			dip := float32(math.Sin(math.Pi * float64(human.DodgePhase())))
			eye.Y -= .42 * dip * dip
			eye = eye.Add(human.Dodge.Travel.Scale(.08 * dip))

		}
		c.First.SetPose(eye, yaw, pitch)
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
