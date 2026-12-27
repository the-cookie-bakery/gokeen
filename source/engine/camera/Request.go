package camera

import maths "gokeen/engine/mathematics"

// Request asks the camera director to cut or blend to a target state.
type Request struct {
	Kind         RequestKind
	Mode         Mode
	State        State
	Duration     float32
	Easing       string
	FieldOfView  float32
	Projection   ProjectionKind
	OrthoHeight  float32
	Shake        float32
	FollowTarget string
	FollowOffset maths.Vec3
	FollowLook   maths.Vec3
}

const (
	RequestCut   RequestKind = "cut"
	RequestBlend RequestKind = "blend"
)

const (
	ModeFirstPerson Mode = "first_person"
	ModeThirdPerson Mode = "third_person"
	ModeScripted    Mode = "scripted"
)
