package main

import (
	"gokeen/assets"
	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
)

// YorpRigSpec maps the 13-joint Yorp skeleton. joint1 is the body/hip, the
// joint7/joint8/joint12 and joint9/joint10/joint11 chains are the legs, and the
// joint2..joint6 chain is the single eye stalk.
func yorpRigSpec(scale float32) animations.RigSpec {
	return animations.RigSpec{
		Name: "yorp", Scale: scale, Body: "joint1",
		Legs: []animations.LegSpec{
			{Hip: "joint7", Knee: "joint8", End: "joint12", Side: 1},
			{Hip: "joint9", Knee: "joint10", End: "joint11", Side: -1},
		},
		EyePivots:     []string{"joint2"},
		GazeBones:     []string{"joint5"},
		GazeOrigins:   []maths.Vec3{maths.V3(0.0, 17.4, 5.7)},
		CycleDistance: 0.82, Stance: 0.56,
		BaseDrop: 0.75, BobAmp: 1.55, Lift: 2.1, StrideMax: 3.2,
		SideSway: 0.22, Lean: 0.14, Twist: 0.09, Roll: 0.08,
		EyeStiffness: 135, EyeDamping: 9.5, EyeDrive: 0.0042,
		ForwardSign: -1, // Yorp mesh is authored facing +Z
	}
}

// GargRigSpec maps the named Garg skeleton. Center carries the body, the two
// foot chains provide IK, and the LEye/SEye chains give two independent
// spring-loaded eyes.
func gargRigSpec(scale float32) animations.RigSpec {
	return animations.RigSpec{
		Name: "garg", Scale: scale, Body: "Center",
		Legs: []animations.LegSpec{
			{Hip: "SFoot1", Knee: "SFoot2", End: "SFoot3", Side: -1},
			{Hip: "LFoot1", Knee: "LFoot2", End: "LFoot3", Side: 1},
		},
		EyePivots: []string{"LEye1", "SEye1"},
		GazeBones: []string{"LEye3", "SEye3"},
		GazeOrigins: []maths.Vec3{
			maths.V3(5.34, 18.67, 5.84),
			maths.V3(-4.81, 13.33, 4.84),
		},
		CycleDistance: 0.84, Stance: 0.60,
		BaseDrop: 0.85, BobAmp: 1.65, Lift: 1.75, StrideMax: 2.4,
		SideSway: 0.32, Lean: 0.10, Twist: 0.07, Roll: 0.065,
		EyeStiffness: 88, EyeDamping: 8.2, EyeDrive: 0.0048,
		ForwardSign: -1, // Garg mesh is authored facing +Z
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

// attachArenaRig wires a procedural rig and an optional idle clip onto a
// rendered actor visual.
func attachArenaRig(store *assets.Store, v *arenaVisual, meshID assets.MeshID, spec animations.RigSpec, idleClip animations.ClipID) {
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
}
