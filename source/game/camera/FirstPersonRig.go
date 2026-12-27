package camera

import enginecamera "gokeen/engine/camera"
import maths "gokeen/engine/mathematics"
import "math"

// FirstPersonRig samples a camera located at the actor's eye and aimed by
// yaw/pitch using the engine forward convention.
type FirstPersonRig struct {
	Position maths.Vec3
	Yaw      float32
	Pitch    float32
	FOV      float32
	Near     float32
	Far      float32
}

// Mode returns the first-person camera mode.
func (r *FirstPersonRig) Mode() enginecamera.Mode {
	return enginecamera.ModeFirstPerson
}

// SetPose updates the eye position and look angles.
func (r *FirstPersonRig) SetPose(position maths.Vec3, yaw, pitch float32) {

	r.Position = position
	r.Yaw = yaw
	r.Pitch = pitch

}

// Sample returns the current first-person camera state.
func (r *FirstPersonRig) Sample(dt float32) enginecamera.State {

	_ = dt
	forward := maths.V3(
		float32(math.Sin(float64(r.Yaw)))*float32(math.Cos(float64(r.Pitch))),
		float32(math.Sin(float64(r.Pitch))),
		-float32(math.Cos(float64(r.Yaw)))*float32(math.Cos(float64(r.Pitch))),
	)
	if forward.LengthSquared() < 1e-8 {

		forward = maths.V3(0, 0, -1)
	}

	fov := r.FOV
	if fov <= 0 {

		fov = 75 * maths.DegToRad
	}

	near := r.Near
	if near <= 0 {

		near = 0.05
	}

	far := r.Far
	if far <= near {

		far = 250
	}

	return enginecamera.State{
		Eye:    r.Position,
		Target: r.Position.Add(forward),
		Up:     maths.V3(0, 1, 0),
		Projection: enginecamera.Projection{
			Kind:        enginecamera.ProjectionPerspective,
			FieldOfView: fov,
			Near:        near,
			Far:         far,
		},
	}

}
