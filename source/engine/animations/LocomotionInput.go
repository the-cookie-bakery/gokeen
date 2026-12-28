package animations

import maths "gokeen/engine/mathematics"

// LocomotionInput is the actor motion that drives the rig, expressed in the
// actor's ground-plane frame. ForwardSpeed is signed along model forward (-Z).
type LocomotionInput struct {
	Speed        float32
	ForwardSpeed float32
	Airborne     bool
	// AuthoredAirPose supplies torso and arm motion for jump/landing.
	// The rig still places the feet and solves the weapon grip.
	AuthoredAirPose  bool
	VerticalVelocity float32
	Holding          bool
	AimPitch         float32
	FireKick         float32
	// LookDir is an optional model-space unit direction toward a focus target
	// (e.g. the player an alien is attacking). LookWeight fades gaze in/out.
	LookDir    maths.Vec3
	LookWeight float32
	// Optional exact gaze target in model-local space. When HasLookTarget is
	// set, each eye aims from its real posed eye position at this point.
	LookTargetLocal maths.Vec3
	HasLookTarget   bool
}
