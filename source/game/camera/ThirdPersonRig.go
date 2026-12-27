package camera

import enginecamera "gokeen/engine/camera"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "math"

// ThirdPersonRig orbits a target point behind and above a character.
type ThirdPersonRig struct {
	Target   maths.Vec3
	Yaw      float32
	Pitch    float32
	Distance float32
	Height   float32
	Shoulder float32
	FOV      float32
	Near     float32
	Far      float32
	Space    physics.Space
}

// Mode returns the third-person camera mode.
func (r *ThirdPersonRig) Mode() enginecamera.Mode {
	return enginecamera.ModeThirdPerson
}

// SetTarget updates the focus point and view angles.
func (r *ThirdPersonRig) SetTarget(target maths.Vec3, yaw, pitch float32) {

	r.Target = target
	r.Yaw = yaw
	r.Pitch = pitch

}

// Sample returns the current third-person camera state.
func (r *ThirdPersonRig) Sample(dt float32) enginecamera.State {

	_ = dt
	distance := r.Distance
	if distance <= 0 {

		distance = 5.5
	}

	height := r.Height
	if height <= 0 {

		height = 1.8
	}

	forward := maths.V3(
		float32(math.Sin(float64(r.Yaw)))*float32(math.Cos(float64(r.Pitch))),
		float32(math.Sin(float64(r.Pitch))),
		-float32(math.Cos(float64(r.Yaw)))*float32(math.Cos(float64(r.Pitch))),
	)
	if forward.LengthSquared() < 1e-8 {

		forward = maths.V3(0, 0, -1)
	}

	right := forward.Cross(maths.V3(0, 1, 0))
	if right.LengthSquared() > 1e-8 {

		right = right.Normalize()
	}

	focus := r.Target.Add(maths.V3(0, height, 0))
	shoulder := right.Scale(r.Shoulder)
	eye := focus.Sub(forward.Scale(distance)).Add(shoulder)
	if r.Space != nil {

		to_eye := eye.Sub(focus)
		eye_distance := to_eye.Length()
		if eye_distance > 0.001 {

			direction := to_eye.Scale(1 / eye_distance)
			if hit, ok := r.Space.Raycast(maths.NewRay(focus, direction), eye_distance); ok == true {

				pulled := hit.Distance - 0.15
				if pulled < 0.4 {

					pulled = 0.4
				}

				if pulled < eye_distance {

					eye = focus.Add(direction.Scale(pulled))
				}

			}

		}

	}
	aim_target := eye.Add(forward)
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
		Eye:    eye,
		Target: aim_target,
		Up:     maths.V3(0, 1, 0),
		Projection: enginecamera.Projection{
			Kind:        enginecamera.ProjectionPerspective,
			FieldOfView: fov,
			Near:        near,
			Far:         far,
		},
	}

}
