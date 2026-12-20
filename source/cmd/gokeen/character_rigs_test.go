package main

import (
	"math"
	"testing"

	"gokeen/assets"
	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
)

func loadRigStore(t *testing.T) *assets.Store {
	t.Helper()
	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func finitePose(pose animations.Pose) bool {
	for _, list := range [][]maths.Mat4{pose.World, pose.Skin} {
		for _, m := range list {
			for _, v := range m {
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
					return false
				}
			}
		}
	}
	return true
}

func TestActualCharacterRigsWalkAndSettle(t *testing.T) {
	store := loadRigStore(t)
	cases := []struct {
		name    string
		mesh    assets.MeshID
		spec    animations.RigSpec
		speed   float32
		wantEye bool
	}{
		{"yorp", "shared/mesh/enemy/yorp_skinned", yorpRigSpec(2.0 / (21.353485 + 14.923365)), 4.4, true},
		{"garg", "shared/mesh/enemy/garg", gargRigSpec(2.9 / (22.170038 + 16.751917)), 3.8, true},
		{"keen", "shared/mesh/character/keen_skinned", keenRigSpec(playerModelScale), 8.0, false},
	}
	const dt = float32(1 / 60.0)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rig, sk, ok := buildLocomotionRig(store, tc.mesh, tc.spec)
			if !ok || rig == nil {
				t.Fatalf("could not build %s rig", tc.name)
			}
			if rig.HasEyes() != tc.wantEye {
				t.Fatalf("hasEyes=%v want %v", rig.HasEyes(), tc.wantEye)
			}
			maxEye, maxFootTravel := float32(0), float32(0)
			// Walking and turning slightly exercises IK, eye springs and the
			// held-arm solver on the real asset skeletons.
			for i := 0; i < 150; i++ {
				in := animations.LocomotionInput{Speed: tc.speed, ForwardSpeed: tc.speed}
				if tc.name == "keen" {
					in.Holding = true
					in.AimPitch = float32(math.Sin(float64(i)*0.04)) * 0.5
				}
				rig.Update(dt, in)
				pose := animations.BuildPose(&sk, rig.Evaluate(nil))
				if !finitePose(pose) {
					t.Fatalf("non-finite walking pose on frame %d", i)
				}
				for _, e := range rig.EyeAngles() {
					if a := float32(math.Abs(float64(e[0]))); a > maxEye {
						maxEye = a
					}
				}
				// Foot chains must stay inside a sane distance of the body.
				for i, b := range sk.Bones {
					pos := pose.World[i].TransformPoint(maths.Vec3{})
					if pos.Length() > 200 {
						t.Fatalf("bone %s exploded to %v", b.Name, pos)
					}
				}
				_ = maxFootTravel
			}
			if tc.wantEye && maxEye < 0.015 {
				t.Fatalf("eye wobble too small: %v", maxEye)
			}
			// Keen: jump, apex, fall, landing and recovery.
			if tc.name == "keen" {
				for _, v := range []float32{9.5, 6, 1, -3, -6, -9.5} {
					rig.Update(dt, animations.LocomotionInput{Speed: 5, Airborne: true, VerticalVelocity: v, Holding: true, AimPitch: -0.2})
					if !finitePose(animations.BuildPose(&sk, rig.Evaluate(nil))) {
						t.Fatalf("non-finite jump pose at vy=%v", v)
					}
				}
				rig.Update(dt, animations.LocomotionInput{Speed: 5, Holding: true})
				for i := 0; i < 30; i++ {
					rig.Update(dt, animations.LocomotionInput{Speed: 5, Holding: true})
					if !finitePose(animations.BuildPose(&sk, rig.Evaluate(nil))) {
						t.Fatalf("non-finite landing pose on frame %d", i)
					}
				}
			}
			// Stop: eyes and gait must settle without NaN or drift.
			for i := 0; i < 180; i++ {
				rig.Update(dt, animations.LocomotionInput{})
				if !finitePose(animations.BuildPose(&sk, rig.Evaluate(nil))) {
					t.Fatalf("non-finite idle pose on frame %d", i)
				}
			}
			for _, e := range rig.EyeAngles() {
				if math.Abs(float64(e[0])) > 0.035 || math.Abs(float64(e[1])) > 0.035 {
					t.Fatalf("eye did not settle: %v", e)
				}
			}
		})
	}
}
