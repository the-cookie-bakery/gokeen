package arena

import "gokeen/engine/animations"

// vorticonRigSpec maps the shared Vorticon biped skeleton. The legs use IK
// from thigh/calf to the foot; arms stay on the authored aiming pose.
func vorticonRigSpec(scale float32) animations.RigSpec {
	return animations.RigSpec{
		Name: "vorticon", Scale: scale, Body: "pelvis",
		Legs: []animations.LegSpec{
			{Hip: "thigh_l", Knee: "calf_l", End: "foot_l", Foot: "foot_l", Side: 1},
			{Hip: "thigh_r", Knee: "calf_r", End: "foot_r", Foot: "foot_r", Side: -1},
		},
		CycleDistance: 1.15, Stance: 0.58,
		BaseDrop: 0.028, BobAmp: 0.052, Lift: 0.085, StrideMax: 0.22,
		SideSway: 0.014, Lean: 0.08, Twist: 0.08, Roll: 0.045,
		ForwardSign: -1, // Blender mesh faces -Y, which maps to engine +Z
	}
}
