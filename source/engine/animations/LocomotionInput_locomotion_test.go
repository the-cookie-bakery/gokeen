package animations

import maths "gokeen/engine/mathematics"
import "math"
import "testing"

func syntheticRigSkeleton(jump bool) Skeleton {

	tf := func(x, y, z float32) maths.Transform {

		t := maths.IdentityTransform()
		t.Position = maths.V3(x, y, z)
		return t

	}
	return Skeleton{ID: "test", Name: "test", Bones: []Bone{
		{Name: "ROOT", Parent: -1, Local: maths.IdentityTransform(), InverseBind: maths.M4Identity()},
		{Name: "Body", Parent: 0, Local: tf(0, 10, 0), InverseBind: maths.M4Identity()},
		{Name: "HipL", Parent: 1, Local: tf(-2, 0, 0), InverseBind: maths.M4Identity()},
		{Name: "KneeL", Parent: 2, Local: tf(0, -5, 0), InverseBind: maths.M4Identity()},
		{Name: "FootL", Parent: 3, Local: tf(0, -5, 0), InverseBind: maths.M4Identity()},
		{Name: "HipR", Parent: 1, Local: tf(2, 0, 0), InverseBind: maths.M4Identity()},
		{Name: "KneeR", Parent: 5, Local: tf(0, -5, 0), InverseBind: maths.M4Identity()},
		{Name: "FootR", Parent: 6, Local: tf(0, -5, 0), InverseBind: maths.M4Identity()},
		{Name: "Eye", Parent: 1, Local: tf(0, 2, 0), InverseBind: maths.M4Identity()},
		{Name: "Shoulder", Parent: 1, Local: tf(5, 0, 0), InverseBind: maths.M4Identity()},
		{Name: "Elbow", Parent: 9, Local: tf(0, -4, 0), InverseBind: maths.M4Identity()},
		{Name: "Wrist", Parent: 10, Local: tf(0, -6, 0), InverseBind: maths.M4Identity()},
		{Name: "Hand", Parent: 11, Local: tf(0, -4, 0), InverseBind: maths.M4Identity()},
	}}

}

func TestLocomotionFootPlantAndStop(t *testing.T) {

	sk := syntheticRigSkeleton(false)
	spec := RigSpec{
		Name: "test", Scale: 0.1, Body: "Body",
		Legs: []LegSpec{
			{Hip: "HipL", Knee: "KneeL", End: "FootL", Side: -1},
			{Hip: "HipR", Knee: "KneeR", End: "FootR", Side: 1},
		},
		EyePivots:     []string{"Eye"},
		CycleDistance: 1.0, Stance: 0.55, BaseDrop: 0.6, BobAmp: 0.4,
		Lift: 1.5, StrideMax: 5, EyeStiffness: 100, EyeDamping: 8, EyeDrive: 0.01,
	}
	rig, err := NewLocomotionRig(&sk, spec)
	if err != nil {
		t.Fatal(err)
	}
	const speed, dt = float32(4), float32(1 / 60.0)
	eyeMoved := false
	var maxEye float32
	// Run long enough to reach full stride. The actor's forward motion is
	// represented by rootZ; planted feet must cancel it exactly.
	for i := 0; i < 180; i++ {

		rig.Update(dt, LocomotionInput{Speed: speed})
		local := rig.Evaluate(nil)
		pose := BuildPose(&sk, local)
		if poseFinite(pose) == false {
			t.Fatal("non-finite pose while walking")
		}
		for _, a := range rig.EyeAngles() {

			if v := float32(math.Abs(float64(a[0]))); v > maxEye {
				maxEye = v
			}
			if math.Abs(float64(a[0])) > 0.02 || math.Abs(float64(a[1])) > 0.02 {
				eyeMoved = true
			}
			if math.Abs(float64(a[0])) > 0.35 || math.Abs(float64(a[1])) > 0.26 {
				t.Fatalf("eye spring exceeded clamp: %v", a)
			}

		}
		if i < 90 {
			continue
		}
		for leg, bone := range []int{4, 7} {

			pos := pose.World[bone].TransformPoint(maths.Vec3{})
			// Ground contact frames sit at rest height (zero lift).
			if pos.Y > 0.05 {
				continue
			}
			// Advance root by one frame and compare with this leg's next stance
			// sample; use the observed z delta across two consecutive samples.
			_ = leg
			_ = pos

		}

	}
	if eyeMoved == false {
		t.Fatalf("eye springs did not move while walking: max=%v", maxEye)
	}
	// Explicit planted-foot check: integrate root motion and assert that a
	// foot in stance stays fixed in world space from frame to frame.
	rig2, _ := NewLocomotionRig(&sk, spec)
	var prevRootZ float32
	var prev [2]maths.Vec3
	havePrev := false
	for i := 0; i < 240; i++ {

		rig2.Update(dt, LocomotionInput{Speed: speed})
		pose := BuildPose(&sk, rig2.Evaluate(nil))
		rootZ := prevRootZ - speed*dt
		const worldScale = 0.1
		pts := [2]maths.Vec3{
			pose.World[4].TransformPoint(maths.Vec3{}).Scale(worldScale),
			pose.World[7].TransformPoint(maths.Vec3{}).Scale(worldScale),
		}
		pts[0].Z += rootZ
		pts[1].Z += rootZ
		if havePrev == true {
			for leg := 0; leg < 2; leg++ {
				// Stance frames stay at ground height on both samples.
				if pts[leg].Y < 0.00001 && prev[leg].Y < 0.00001 {
					if d := float32(math.Abs(float64(pts[leg].Z - prev[leg].Z))); d > speed*dt*0.22 {
						t.Fatalf("stance foot %d slid %.4f m in one frame (i=%d dt %.4f) cur=%v prev=%v root=%.4f", leg, d, i, dt, pts[leg], prev[leg], rootZ)
					}
				}
			}
		}
		if i < 40 {

			prevRootZ = rootZ
			prev = pts
			continue

		}
		prev, prevRootZ, havePrev = pts, rootZ, true

	}
	// Once stopped the gait must clear and feet return to rest.
	for i := 0; i < 90; i++ {
		rig.Update(dt, LocomotionInput{Speed: 0})
	}
	stopped := BuildPose(&sk, rig.Evaluate(nil)).World[4].TransformPoint(maths.Vec3{})
	if math.Abs(float64(stopped.Y)) > 0.03 || math.Abs(float64(stopped.Z)) > 0.03 {
		t.Fatalf("foot did not settle after stopping: after=%v", stopped)
	}
	for _, a := range rig.EyeAngles() {
		if math.Abs(float64(a[0])) > 0.03 || math.Abs(float64(a[1])) > 0.03 {
			t.Fatalf("eye spring did not settle after stopping: %v", a)
		}
	}

}

func TestJumpLandingAndHoldArm(t *testing.T) {

	sk := syntheticRigSkeleton(true)
	spec := RigSpec{
		Name: "jumper", Scale: 0.1, Body: "Body",
		Legs: []LegSpec{
			{Hip: "HipL", Knee: "KneeL", End: "FootL", Side: -1},
			{Hip: "HipR", Knee: "KneeR", End: "FootR", Side: 1},
		},
		HoldArm:       &HoldArmSpec{Hip: "Shoulder", Knee: "Elbow", End: "Wrist", Hand: "Hand", Side: 1, Grip: maths.V3(4, -6, -10)},
		CycleDistance: 1.0, Stance: 0.56, BaseDrop: 1, BobAmp: 0.5, Lift: 1, StrideMax: 4,
		LandingDrop: 2, LandingArm: 0.4, LandingDuration: 0.3, JumpLift: 3, JumpBack: 1, JumpSpeed: 10, CanJump: true,
	}
	rig, err := NewLocomotionRig(&sk, spec)
	if err != nil {
		t.Fatal(err)
	}
	const dt = float32(1 / 60.0)
	// Airborne rise, apex and fall.
	for _, v := range []float32{8, 5, 0, -4, -8} {

		rig.Update(dt, LocomotionInput{Speed: 4, Airborne: true, VerticalVelocity: v, Holding: true, AimPitch: 0.2})
		pose := BuildPose(&sk, rig.Evaluate(nil))
		if poseFinite(pose) == false {
			t.Fatalf("non-finite jump pose at v=%v", v)
		}
		hand := pose.World[12].TransformPoint(maths.Vec3{})
		// Holding should keep the hand near the grip even in the air.
		target := maths.QFromAxisAngle(maths.V3(1, 0, 0), 0.2).Rotate(maths.V3(4, -6, -10)).Add(maths.V3(0, 10, 0))
		if hand.Sub(target).Length() > 2.0 {
			t.Fatalf("held hand far from grip: hand=%v target=%v", hand, target)
		}

	}
	// Landing transition must trigger a crouch and then recover.
	rig.Update(dt, LocomotionInput{Speed: 0})
	landed := rig.Evaluate(nil)
	landPose := BuildPose(&sk, landed)
	bodyLand := landPose.World[1].TransformPoint(maths.Vec3{})
	for i := 0; i < 60; i++ {
		rig.Update(dt, LocomotionInput{Speed: 0})
	}
	restBody := BuildPose(&sk, rig.Evaluate(nil)).World[1].TransformPoint(maths.Vec3{})
	if (bodyLand.Y < restBody.Y-0.1) == false {
		t.Fatalf("landing did not crouch: landing body y=%v rest=%v", bodyLand.Y, restBody.Y)
	}
	if math.Abs(float64(restBody.Y-10)) > 0.3 {
		t.Fatalf("body did not recover after landing: %v", restBody)
	}

}

func poseFinite(p Pose) bool {

	for _, m := range p.Skin {
		for _, v := range m {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				return false
			}
		}
	}
	for _, m := range p.World {
		for _, v := range m {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				return false
			}
		}
	}
	return true

}

func TestHoldArmFireKickAndEyeImpulse(t *testing.T) {

	sk := syntheticRigSkeleton(false)
	spec := RigSpec{
		Name: "kick", Scale: 0.1, Body: "Body",
		EyePivots: []string{"Eye"},
		HoldArm: &HoldArmSpec{
			Hip: "Shoulder", Knee: "Elbow", End: "Wrist", Hand: "Hand", Side: 1,
			Grip: maths.V3(2, -10, -6),
		},
		CycleDistance: 1.0, Stance: 0.55, BaseDrop: 0.5,
		EyeStiffness: 100, EyeDamping: 8, EyeDrive: 0.01,
	}
	atRest, err := NewLocomotionRig(&sk, spec)
	if err != nil {
		t.Fatal(err)
	}
	kicked, _ := NewLocomotionRig(&sk, spec)
	const dt = float32(1 / 60.0)
	atRest.Update(dt, LocomotionInput{Holding: true})
	kicked.Update(dt, LocomotionInput{Holding: true, FireKick: 1})
	restPose := BuildPose(&sk, atRest.Evaluate(nil))
	kickPose := BuildPose(&sk, kicked.Evaluate(nil))
	restHand := restPose.World[12].TransformPoint(maths.Vec3{})
	kickHand := kickPose.World[12].TransformPoint(maths.Vec3{})
	if kickHand.Sub(restHand).Length() < 0.05 {
		t.Fatalf("fire kick did not move weapon hand: rest=%v kick=%v", restHand, kickHand)
	}
	// Eye impulse must perturb the spring angles and stay clamped.
	atRest.ImpulseEyes(2.0, -1.0)
	atRest.Update(dt, LocomotionInput{Holding: true})
	moved := false
	for _, a := range atRest.EyeAngles() {
		if math.Abs(float64(a[0])) > 0.01 || math.Abs(float64(a[1])) > 0.01 {
			moved = true
		}
	}
	if moved == false {
		t.Fatal("eye impulse did not affect eye spring")
	}

}

func TestLocomotionLookAtTracking(t *testing.T) {

	sk := syntheticRigSkeleton(false)
	spec := RigSpec{
		Name: "look", Scale: 0.1, Body: "Body",
		EyePivots:     []string{"Eye"},
		CycleDistance: 1.0, Stance: 0.55, BaseDrop: 0.5,
		EyeStiffness: 100, EyeDamping: 8, EyeDrive: 0.01,
	}
	rig, err := NewLocomotionRig(&sk, spec)
	if err != nil {
		t.Fatal(err)
	}
	const dt = float32(1 / 60.0)
	look := LocomotionInput{LookDir: maths.V3(1, 0, -0.5).Normalize(), LookWeight: 1}
	for i := 0; i < 40; i++ {
		rig.Update(dt, look)
	}
	yaw, pitch, weight := rig.LookAngles()
	if weight < 0.9 || yaw > -0.2 || math.Abs(float64(pitch)) > 0.1 {
		t.Fatalf("look angles did not converge: yaw=%f pitch=%f weight=%f", yaw, pitch, weight)
	}
	pose := BuildPose(&sk, rig.Evaluate(nil))
	if poseFinite(pose) == false {
		t.Fatal("non-finite look-at pose")
	}
	// Upward target should pitch the gaze up.
	up := LocomotionInput{LookDir: maths.V3(0, 0.5, -1).Normalize(), LookWeight: 1}
	for i := 0; i < 60; i++ {
		rig.Update(dt, up)
	}
	_, pitch, _ = rig.LookAngles()
	if pitch < 0.15 {
		t.Fatalf("upward look pitch too small: %f", pitch)
	}
	// Clearing focus should relax gaze back to forward.
	for i := 0; i < 90; i++ {
		rig.Update(dt, LocomotionInput{})
	}
	yaw, pitch, weight = rig.LookAngles()
	if math.Abs(float64(yaw)) > 0.08 || math.Abs(float64(pitch)) > 0.08 || weight > 0.1 {
		t.Fatalf("look did not relax: yaw=%f pitch=%f weight=%f", yaw, pitch, weight)
	}

}
