package arena

import (
	"gokeen/assets"
	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
)

const PlayerModelScale = float32(0.036)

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
			maths.V3(-0.28, 1.79, 0.22),
			maths.V3(0.32, 1.67, 0.20),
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

// vorticonRigSpec maps the Vorticon grunt's biped skeleton. The legs use IK
// from thigh/calf to the foot; arms stay on the authored aiming pose.
func vorticonRigSpec(scale float32) animations.RigSpec {
	return animations.RigSpec{
		Name: "vorticon", Scale: scale, Body: "pelvis",
		Legs: []animations.LegSpec{
			{Hip: "thigh_l", Knee: "calf_l", End: "foot_l", Side: 1},
			{Hip: "thigh_r", Knee: "calf_r", End: "foot_r", Side: -1},
		},
		CycleDistance: 1.15, Stance: 0.58,
		BaseDrop: 0.028, BobAmp: 0.052, Lift: 0.085, StrideMax: 0.22,
		SideSway: 0.014, Lean: 0.08, Twist: 0.08, Roll: 0.045,
		ForwardSign: -1, // Blender mesh faces -Y, which maps to engine +Z
	}
}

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

// buildLocomotionRig resolves the skeleton for a mesh and constructs a fresh
// per-instance rig.
func buildLocomotionRig(store *assets.Store, meshID assets.MeshID, spec animations.RigSpec) (*animations.LocomotionRig, animations.Skeleton, bool) {
	mesh, err := store.Mesh(meshID)
	if err != nil || mesh.Skeleton == "" {
		return nil, animations.Skeleton{}, false
	}
	sk, err := store.Skeleton(mesh.Skeleton)
	if err != nil {
		return nil, animations.Skeleton{}, false
	}
	rig, err := animations.NewLocomotionRig(&sk, spec)
	if err != nil {
		return nil, sk, false
	}
	return rig, sk, true
}

// attachRig wires a procedural rig and an optional idle clip onto a
// rendered actor visual.
func attachRig(store *assets.Store, v *Visual, meshID assets.MeshID, spec animations.RigSpec, idleClip animations.ClipID) {
	rig, sk, ok := buildLocomotionRig(store, meshID, spec)
	if !ok {
		return
	}
	v.rig = rig
	v.rigSkeleton = &sk
	if idleClip != "" {
		if clip, err := store.Clip(idleClip); err == nil {
			v.rigClip = &clip
		}
	}
	if clip, err := store.Clip(animations.ClipID("shared/clip/enemy/" + spec.Name + "_die")); err == nil {
		v.deathClip = &clip
	}
}
