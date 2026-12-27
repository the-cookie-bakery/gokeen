package animations

import maths "gokeen/engine/mathematics"

// RigSpec describes how a procedural locomotion rig drives a skeleton. All
// distances are in model units (the same units as the skeleton and mesh), while
// CycleDistance is in world metres per full left-right gait cycle.
type RigSpec struct {
	Name      string
	Scale     float32
	Body      string
	Legs      []LegSpec
	Arms      []ArmSpec
	HoldArm   *HoldArmSpec
	Stalks    []StalkSpec
	EyePivots []string
	// GazeBones are the eye-geometry bones (descendants of the pivots) used to
	// measure and correct the actual pupil direction when looking at a target.
	// Missing entries fall back to the corresponding pivot bone.
	GazeBones []string
	// GazeOrigins are bind/model-space eye centres for the GazeBones, used as
	// the ray origin when aiming each eye at a focus point.
	GazeOrigins     []maths.Vec3
	CycleDistance   float32
	Stance          float32
	BaseDrop        float32
	BobAmp          float32
	Lift            float32
	StrideMax       float32
	SideSway        float32
	Lean            float32
	Twist           float32
	Roll            float32
	EyeStiffness    float32
	EyeDamping      float32
	EyeDrive        float32
	LandingDrop     float32
	LandingArm      float32
	LandingDuration float32
	JumpLift        float32
	JumpBack        float32
	JumpSpeed       float32
	CanJump         bool
	// ForwardSign selects the model-space front axis: +1 means -Z (Keen),
	// -1 means +Z (legacy Yorp/Garg meshes authored facing +Z).
	ForwardSign float32
}
