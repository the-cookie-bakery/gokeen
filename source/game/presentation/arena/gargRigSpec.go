package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"

// gargRigSpec maps the blended Garg skeleton. pelvis carries the body, the two
// leg chains provide IK, and the eye_l/eye_r chains give two independent
// spring-loaded eyes.
func gargRigSpec(scale float32) animations.RigSpec {
	return animations.RigSpec{
		Name: "garg", Scale: scale, Body: "pelvis",
		Legs: []animations.LegSpec{
			{Hip: "leg_r_01", Knee: "leg_r_02", End: "leg_r_03", Side: -1},
			{Hip: "leg_l_01", Knee: "leg_l_02", End: "leg_l_03", Side: 1},
		},
		EyePivots: []string{"eye_l_01", "eye_r_01"},
		GazeBones: []string{"eye_l_03", "eye_r_03"},
		GazeOrigins: []maths.Vec3{
			maths.V3(-0.36, 1.75, 0.2219),
			maths.V3(0.36, 1.75, 0.2219),
		},
		// Metric-sized (~1.97 units tall) equivalent of the legacy 38.9-unit
		// rig spatial values, preserving the old world-space step and bob.
		CycleDistance: 0.84, Stance: 0.60,
		BaseDrop: 0.043, BobAmp: 0.084, Lift: 0.089, StrideMax: 0.121,
		SideSway: 0.016, Lean: 0.10, Twist: 0.07, Roll: 0.065,
		EyeStiffness: 88, EyeDamping: 8.2, EyeDrive: 0.095,
		ForwardSign: -1, // Garg mesh is authored facing +Z
	}
}
