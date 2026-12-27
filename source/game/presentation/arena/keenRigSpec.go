package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"

// keenRigSpec maps Keen's named skeleton. The legs use two-bone IK to the
// ankles with level feet, and shouldered arms balance the jump.
func keenRigSpec(scale float32) animations.RigSpec {
	return animations.RigSpec{
		Name: "keen", Scale: scale, Body: "ShoulderC",
		Legs: []animations.LegSpec{
			{Hip: "PelvisL", Knee: "KneeL", End: "AnkleL", Foot: "FootL", Side: -1},
			{Hip: "PelvisR", Knee: "KneeR", End: "AnkleR", Foot: "FootR", Side: 1},
		},
		Arms: []animations.ArmSpec{
			{Bone: "ShoulderL", Parent: "ShoulderC", Side: -1},
			{Bone: "ShoulderR", Parent: "ShoulderC", Side: 1},
		},
		HoldArm: &animations.HoldArmSpec{
			Hip: "ShoulderR", Knee: "ElbowR", End: "WristR", Hand: "HandR", Side: 1,
			Grip: maths.V3(6, -6, -15),
		},
		CycleDistance: 1.7, Stance: 0.56,
		BaseDrop: 4.2, BobAmp: 1.75, Lift: 7.2, StrideMax: 11.0,
		SideSway: 0.85, Lean: 0.12, Twist: 0.12, Roll: 0.055,
		LandingDrop: 7.5, LandingArm: 0.45, LandingDuration: 0.30,
		JumpLift: 8.0, JumpBack: 3.2, JumpSpeed: 9.5, CanJump: true,
	}
}
