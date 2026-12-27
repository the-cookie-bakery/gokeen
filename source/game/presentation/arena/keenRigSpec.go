package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"

// keenRigSpec maps Keen's right-handed skeleton. The pelvis carries
// the body, the legs use two-bone IK to the ankles with level feet, and the
// right arm holds the zap pistol at the chest grip.
func keenRigSpec(scale float32) animations.RigSpec {
	return animations.RigSpec{
		Name: "keen", Scale: scale, Body: "PelvisC",
		// The shoes are weighted to the ankles, so level those bones directly.
		Legs: []animations.LegSpec{
			{Hip: "PelvisL", Knee: "KneeL", End: "AnkleL", Foot: "AnkleL", Side: 1},
			{Hip: "PelvisR", Knee: "KneeR", End: "AnkleR", Foot: "AnkleR", Side: -1},
		},
		Arms: []animations.ArmSpec{
			{Bone: "ShoulderL", Parent: "ShoulderC", Side: 1},
			{Bone: "ShoulderR", Parent: "ShoulderC", Side: -1},
		},
		HoldArm: &animations.HoldArmSpec{
			Hip: "ShoulderR", Knee: "ElbowR", End: "WristR", Hand: "HandR", Side: -1,
			Grip: maths.V3(-0.235, 0.240, -0.335),
		},
		CycleDistance: 1.10, Stance: 0.56,
		BaseDrop: 0.070, BobAmp: 0.030, Lift: 0.140, StrideMax: 0.300,
		SideSway: 0.015, Lean: 0.12, Twist: 0.10, Roll: 0.050,
		LandingDrop: 0.120, LandingArm: 0.45, LandingDuration: 0.30,
		JumpLift: 0.200, JumpBack: 0.080, JumpSpeed: 9.5, CanJump: true,
		ForwardSign: -1, // Blender mesh faces -Y, which maps to engine +Z
	}
}
