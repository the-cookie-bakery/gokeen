package arena

import "gokeen/assets"
import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "math"
import "testing"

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

func TestGargEyesKeepSwayingWhileTrackingNearbyTarget(t *testing.T) {

	store := loadRigStore(t)
	spec := gargRigSpec(1)
	rig, sk, ok := buildLocomotionRig(store, "shared/mesh/enemy/garg", spec)
	if ok == false {
		t.Fatal("missing Garg rig")
	}
	scan, err := store.Clip("shared/clip/enemy/garg_think")
	if err != nil {
		t.Fatal(err)
	}
	var start [2]maths.Vec3
	var sideways, depth [2]float32
	const dt = 1.0 / 60
	for frame := 0; frame < 180; frame++ {

		target := maths.V3(.2*float32(math.Sin(float64(frame)*.05)), 1.55, 1.7)
		rig.Update(dt, animations.LocomotionInput{
			LookDir: target.Sub(maths.V3(0, 1.75, 0)).Normalize(), LookWeight: 1,
			LookTargetLocal: target, HasLookTarget: true,
		})
		local := rig.EvaluateBody(rig.BasePose(&scan, float32(frame)*dt))
		// Charge lean must be accounted for before solving each pupil.
		animations.ApplyModelSpaceOffset(local, &sk, "pelvis", maths.QFromEuler(-.16, 0, 0), maths.Vec3{})
		rig.ApplyEyes(local)
		if frame < 60 {
			continue
		}
		pose := animations.BuildPose(&sk, local)
		for i, name := range spec.GazeBones {

			skin := pose.Skin[animations.BoneIndex(&sk, name)]
			origin := skin.TransformPoint(spec.GazeOrigins[i])
			dir := skin.TransformVector(maths.V3(0, 0, 1)).Normalize()
			if dir.Dot(target.Sub(origin).Normalize()) < .999 {
				t.Fatalf("%s missed the moving target at frame %d", name, frame)
			}
			if frame == 60 {
				start[i] = origin
			}
			delta := origin.Sub(start[i])
			sideways[i] = max(sideways[i], float32(math.Abs(float64(delta.X))))
			depth[i] = max(depth[i], float32(math.Abs(float64(delta.Z))))

		}

	}
	for i, name := range spec.GazeBones {
		if sideways[i] < .035 || depth[i] < .025 {
			t.Errorf("%s lost sway during focus: lateral=%f depth=%f", name, sideways[i], depth[i])
		}
	}

}

func TestYorpEyeStemCurvesTowardFocusAndScansWhenIdle(t *testing.T) {

	store := loadRigStore(t)
	mesh, err := store.Mesh("shared/mesh/enemy/yorp")
	if err != nil {
		t.Fatal(err)
	}
	scale := float32(2.0) / (mesh.Bounds.Max.Y - mesh.Bounds.Min.Y)
	rig, sk, ok := buildLocomotionRig(store, "shared/mesh/enemy/yorp", yorpRigSpec(scale))
	if ok == false || rig == nil {
		t.Fatal("could not build yorp rig")
	}
	idx := func(name string) int {

		i := animations.BoneIndex(&sk, name)
		if i < 0 {
			t.Fatalf("missing bone %s", name)
		}
		return i

	}
	n1, n2, head, eye := idx("neck_01"), idx("neck_02"), idx("head"), idx("eye")
	const dt = float32(1 / 60.0)
	restLocal := make([]maths.Transform, len(sk.Bones))
	for i, b := range sk.Bones {
		restLocal[i] = b.Local
	}
	rest := animations.BuildPose(&sk, restLocal)
	restEye := rest.World[eye].TransformPoint(maths.Vec3{})
	// Focus a target off to Yorp's model-left (+X) side.
	lookDir := maths.V3(0.72, 0.04, 0.69).Normalize()
	for i := 0; i < 90; i++ {

		rig.Update(dt, animations.LocomotionInput{
			LookDir: lookDir, LookWeight: 1,
			LookTargetLocal: maths.V3(3.2, 1.25, 3.0), HasLookTarget: true,
		})
		_ = rig.Evaluate(nil)

	}
	pose := animations.BuildPose(&sk, rig.Evaluate(nil))
	p1 := pose.World[n1].TransformPoint(maths.Vec3{})
	p2 := pose.World[n2].TransformPoint(maths.Vec3{})
	p3 := pose.World[head].TransformPoint(maths.Vec3{})
	eyePos := pose.World[eye].TransformPoint(maths.Vec3{})
	if eyePos.X-restEye.X < 0.12 {
		t.Fatalf("eye stem did not lean toward focused target: restX=%v posX=%v", restEye.X, eyePos.X)
	}
	seg1 := p2.Sub(p1).Normalize()
	seg2 := p3.Sub(p2).Normalize()
	bend := float32(math.Acos(float64(math.Max(-1, math.Min(1, float64(seg1.Dot(seg2)))))))
	if bend < 0.05 {
		t.Fatalf("eye stem is too straight (bend=%v rad); p1=%v p2=%v p3=%v eye=%v", bend, p1, p2, p3, eyePos)
	}
	gaze := pose.Skin[eye].TransformVector(maths.V3(0, 0, 1)).Normalize()
	if gaze.Dot(lookDir) < 0.97 {
		t.Fatalf("eye gaze %v does not track focused target direction %v", gaze, lookDir)
	}

	// With no focused target the stem performs a slow left/right alert scan.
	idle, skIdle, ok := buildLocomotionRig(store, "shared/mesh/enemy/yorp", yorpRigSpec(scale))
	if ok == false || idle == nil {
		t.Fatal("could not build idle yorp rig")
	}
	_ = skIdle
	minX, maxX := float32(1e9), float32(-1e9)
	for i := 0; i < 300; i++ {

		idle.Update(dt, animations.LocomotionInput{})
		pose := animations.BuildPose(&sk, idle.Evaluate(nil))
		x := pose.World[eye].TransformPoint(maths.Vec3{}).X
		if x < minX {
			minX = x
		}
		if x > maxX {
			maxX = x
		}

	}
	if maxX < 0.015 || minX > -0.015 {
		t.Fatalf("idle eye stem scan range [%v, %v] is not a visible left/right curve", minX, maxX)
	}

}

func TestActualCharacterRigsWalkAndSettle(t *testing.T) {

	store := loadRigStore(t)
	cases := []struct {
		name         string
		mesh         assets.MeshID
		makeSpec     func(float32) animations.RigSpec
		targetHeight float32 // arena actor height; zero uses fixedScale
		fixedScale   float32
		speed        float32
		wantEye      bool
	}{
		{"yorp", "shared/mesh/enemy/yorp", yorpRigSpec, 2.0, 0, 4.4, true},
		{"garg", "shared/mesh/enemy/garg", gargRigSpec, 2.9, 0, 3.8, true},
		{"keen", "shared/mesh/character/keen_skinned", keenRigSpec, 0, PlayerModelScale, 8.0, false},
	}
	const dt = float32(1 / 60.0)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {

			scale := tc.fixedScale
			if tc.targetHeight > 0 {

				mesh, err := store.Mesh(tc.mesh)
				if err != nil {
					t.Fatal(err)
				}
				scale = tc.targetHeight / (mesh.Bounds.Max.Y - mesh.Bounds.Min.Y)

			}
			rig, sk, ok := buildLocomotionRig(store, tc.mesh, tc.makeSpec(scale))
			if ok == false || rig == nil {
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
				if finitePose(pose) == false {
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
					if finitePose(animations.BuildPose(&sk, rig.Evaluate(nil))) == false {
						t.Fatalf("non-finite jump pose at vy=%v", v)
					}

				}
				rig.Update(dt, animations.LocomotionInput{Speed: 5, Holding: true})
				for i := 0; i < 30; i++ {

					rig.Update(dt, animations.LocomotionInput{Speed: 5, Holding: true})
					if finitePose(animations.BuildPose(&sk, rig.Evaluate(nil))) == false {
						t.Fatalf("non-finite landing pose on frame %d", i)
					}

				}

			}
			// Stop: eyes and gait must settle without NaN or drift.
			for i := 0; i < 180; i++ {

				rig.Update(dt, animations.LocomotionInput{})
				if finitePose(animations.BuildPose(&sk, rig.Evaluate(nil))) == false {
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

// TestArenaEnemyGaitStaysWorldScaled guards the model-unit convention of
// LocomotionRig. Enemy meshes are metric-sized now, so a leftover legacy-unit
// bob/lift constant turns into metres of hopping once the arena scales the
// model to actor height.
func TestArenaEnemyGaitStaysWorldScaled(t *testing.T) {

	store := loadRigStore(t)
	cases := []struct {
		name         string
		mesh         assets.MeshID
		makeSpec     func(float32) animations.RigSpec
		targetHeight float32
		speed        float32
	}{
		{"yorp", "shared/mesh/enemy/yorp", yorpRigSpec, 2.0, 4.4},
		{"garg", "shared/mesh/enemy/garg", gargRigSpec, 2.9, 3.8},
	}
	const dt = float32(1 / 60.0)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {

			mesh, err := store.Mesh(tc.mesh)
			if err != nil {
				t.Fatal(err)
			}
			scale := tc.targetHeight / (mesh.Bounds.Max.Y - mesh.Bounds.Min.Y)
			spec := tc.makeSpec(scale)
			rig, sk, ok := buildLocomotionRig(store, tc.mesh, spec)
			if ok == false || rig == nil {
				t.Fatalf("could not build %s rig", tc.name)
			}
			restLocal := make([]maths.Transform, len(sk.Bones))
			for i, b := range sk.Bones {
				restLocal[i] = b.Local
			}
			rest := animations.BuildPose(&sk, restLocal)
			bodyIdx := animations.BoneIndex(&sk, spec.Body)
			if bodyIdx < 0 {
				t.Fatalf("missing body bone %q", spec.Body)
			}
			footIdx := make([]int, 0, len(spec.Legs))
			for _, leg := range spec.Legs {

				idx := animations.BoneIndex(&sk, leg.End)
				if idx < 0 {
					t.Fatalf("missing foot bone %q", leg.End)
				}
				footIdx = append(footIdx, idx)

			}
			restBodyY := rest.World[bodyIdx].TransformPoint(maths.Vec3{}).Y
			restFootY := make([]float32, len(footIdx))
			for i, idx := range footIdx {
				restFootY[i] = rest.World[idx].TransformPoint(maths.Vec3{}).Y
			}
			maxBodyBobWorld, maxFootLiftWorld := float32(0), float32(0)
			for i := 0; i < 240; i++ {

				rig.Update(dt, animations.LocomotionInput{Speed: tc.speed, ForwardSpeed: tc.speed})
				pose := animations.BuildPose(&sk, rig.Evaluate(nil))
				if finitePose(pose) == false {
					t.Fatalf("non-finite walking pose on frame %d", i)
				}
				bodyY := pose.World[bodyIdx].TransformPoint(maths.Vec3{}).Y
				if d := float32(math.Abs(float64(bodyY-restBodyY))) * scale; d > maxBodyBobWorld {
					maxBodyBobWorld = d
				}
				for fi, idx := range footIdx {

					footY := pose.World[idx].TransformPoint(maths.Vec3{}).Y
					if d := float32(math.Abs(float64(footY-restFootY[fi]))) * scale; d > maxFootLiftWorld {
						maxFootLiftWorld = d
					}

				}

			}
			if maxBodyBobWorld > 0.20 {
				t.Fatalf("body hops %.3fm in world space; model-space rig offsets are not scaled for this mesh", maxBodyBobWorld)
			}
			if maxFootLiftWorld > 0.25 {
				t.Fatalf("foot lifts %.3fm in world space; gait lift is far too large", maxFootLiftWorld)
			}
			if maxBodyBobWorld < 0.005 || maxFootLiftWorld < 0.02 {
				t.Fatalf("walking motion collapsed: body=%.3fm foot=%.3fm", maxBodyBobWorld, maxFootLiftWorld)
			}

		})
	}

}
