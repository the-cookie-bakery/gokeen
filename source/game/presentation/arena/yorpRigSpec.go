package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"

// yorpRigSpec maps the blended Yorp skeleton. pelvis carries the body, the
// leg_l/leg_r chains provide IK, and neck_01/neck_02/head carry the long neck
// with an independent eye bone for gaze.
func yorpRigSpec(scale float32) animations.RigSpec {
	return animations.RigSpec{
		Name: "yorp", Scale: scale, Body: "pelvis",
		Legs: []animations.LegSpec{
			{Hip: "leg_l_01", Knee: "leg_l_02", End: "leg_l_03", Side: 1},
			{Hip: "leg_r_01", Knee: "leg_r_02", End: "leg_r_03", Side: -1},
		},
		EyePivots:   []string{"eye"},
		GazeBones:   []string{"eye"},
		GazeOrigins: []maths.Vec3{maths.V3(0.0, 1.215, 0.175)},
		Stalks: []animations.StalkSpec{{
			Bones:        []string{"neck_01", "neck_02", "head"},
			YawWeights:   []float32{0.28, 0.44, 0.28},
			PitchWeights: []float32{0.32, 0.42, 0.26},
			MaxYaw:       0.84,
			MaxPitchUp:   0.61,
			MaxPitchDown: 0.38,
			IdleYaw:      0.20,
			IdlePitch:    0.055,
			IdleSpeed:    0.30,
		}},
		// Spatial rig values are in model units. The blended Yorp is metric
		// sized (~1.38 units tall), so these are the legacy gait values divided
		// by the old 36.3-unit model height and multiplied by the new height.
		CycleDistance: 0.82, Stance: 0.56,
		BaseDrop: 0.0285, BobAmp: 0.0587, Lift: 0.080, StrideMax: 0.122,
		SideSway: 0.0084, Lean: 0.14, Twist: 0.09, Roll: 0.08,
		// EyeDrive converts model-unit body velocity into angular drive, so it
		// scales inversely with the spatial values above.
		EyeStiffness: 135, EyeDamping: 9.5, EyeDrive: 0.110,
		ForwardSign: -1, // Yorp mesh is authored facing +Z
	}
}
