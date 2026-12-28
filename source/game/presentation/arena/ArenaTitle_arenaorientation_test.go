package arena

import "gokeen/assets"
import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "math"
import "testing"

func TestAlienFacingAndEyeGazeTowardsFocus(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	type specCase struct {
		kind     session.ActorKind
		mesh     assets.MeshID
		spec     animations.RigSpec
		idleClip animations.ClipID
		eyeBones []string
	}
	cases := []specCase{
		{session.KindYorp, "shared/mesh/enemy/yorp", yorpRigSpec(2.0 / 36.0), "shared/clip/enemy/yorp_think", []string{"eye"}},
		{session.KindGarg, "shared/mesh/enemy/garg", gargRigSpec(2.9 / 38.0), "shared/clip/enemy/garg_think", []string{"eye_l_03", "eye_r_03"}},
	}
	targets := []maths.Vec3{
		maths.V3(6, 1.5, 0),
		maths.V3(-5, 1.2, 4),
		maths.V3(2, 1.4, -7),
	}
	for _, tc := range cases {
		for _, speed := range []float32{0, 3.0} {
			for _, targetPos := range targets {

				rig, sk, ok := buildLocomotionRig(store, tc.mesh, tc.spec)
				if ok == false {
					t.Fatalf("%s: rig build failed", tc.kind)
				}
				actor := &session.Actor{ID: 1, Kind: tc.kind, Team: session.TeamAlien, Alive: true, Position: maths.V3(0, 2, 0)}
				target := &session.Actor{ID: 2, Kind: session.KindKeen, Team: session.TeamKeen, Alive: true, Position: maths.V3(targetPos.X, 0, targetPos.Z)}
				to := target.FocusPoint().Sub(actor.Eye())
				if to.LengthSquared() < 1e-6 {
					t.Fatal("degenerate target")
				}
				actor.Yaw = session.YawFromDirection(maths.V3(to.X, 0, to.Z))
				actor.Focus = target.ID + 1
				lookup := func(id session.ActorID) *session.Actor {

					if id == target.ID {
						return target
					}
					return nil

				}
				m, _ := store.Mesh(tc.mesh)
				scale := float32(1)
				if tc.kind == session.KindYorp {
					scale = 2.0 / (m.Bounds.Max.Y - m.Bounds.Min.Y)
				} else {
					scale = 2.9 / (m.Bounds.Max.Y - m.Bounds.Min.Y)
				}
				offsetY := -m.Bounds.Min.Y * scale
				lookDir, lookTarget, lookW := focusLookInput(actor, lookup, scale, offsetY)
				if lookW != 1 {
					t.Fatalf("%s: expected active focus look", tc.kind)
				}
				var base []maths.Transform
				var clip *animations.Clip
				if speed <= 0.25 {
					if c, err := store.Clip(tc.idleClip); err == nil {
						clip = &c
					}
				}
				const dt = float32(1 / 60.0)
				for i := 0; i < 90; i++ {

					rig.Update(dt, animations.LocomotionInput{
						Speed: speed, LookDir: lookDir, LookWeight: lookW,
						LookTargetLocal: lookTarget, HasLookTarget: true,
					})
					if clip != nil {
						base = rig.BasePose(clip, float32(i)*dt)
					} else {
						base = nil
					}
					_ = rig.Evaluate(base)

				}
				local := rig.Evaluate(base)
				pose := animations.BuildPose(&sk, local)
				// Body front axis (+Z in mesh space) must point along actor aim.
				frontWorld := actorVisualRotation(actor).Rotate(maths.V3(0, 0, 1)).Normalize()
				aim := session.AimDirection(actor.Yaw, 0)
				if frontWorld.Dot(aim) < 0.99 {
					t.Fatalf("%s speed=%v: body front %v != aim %v", tc.kind, speed, frontWorld, aim)
				}
				// Skin-space pupil direction (bind gaze is +Z) must point at target.
				for _, eyeName := range tc.eyeBones {

					idx := animations.BoneIndex(&sk, eyeName)
					if idx < 0 {
						t.Fatalf("%s: missing eye bone %s", tc.kind, eyeName)
					}
					gazeModel := pose.Skin[idx].TransformVector(maths.V3(0, 0, 1)).Normalize()
					gazeWorld := actorVisualRotation(actor).Rotate(gazeModel).Normalize()
					// Actual world eye centre from the posed gaze geometry.
					var bindOrigin maths.Vec3
					for i, name := range tc.spec.GazeBones {
						if name == eyeName && i < len(tc.spec.GazeOrigins) {
							bindOrigin = tc.spec.GazeOrigins[i]
						}
					}
					eyePosLocal := pose.Skin[idx].TransformPoint(bindOrigin)
					eyeWorld := actor.Position.Add(maths.V3(0, offsetY, 0)).Add(actorVisualRotation(actor).Rotate(eyePosLocal.Scale(scale)))
					wantDir := target.FocusPoint().Sub(eyeWorld).Normalize()
					dot := float64(gazeWorld.Dot(wantDir))
					if dot > 1 {
						dot = 1
					}
					if dot < -1 {
						dot = -1
					}
					errAngle := math.Acos(dot)
					t.Logf("%s speed=%.1f target=(%.0f,%.0f) eye=%s gazeErrDeg=%.1f", tc.kind, speed, targetPos.X, targetPos.Z, eyeName, errAngle*180/math.Pi)
					if errAngle > 8*math.Pi/180 {
						t.Fatalf("%s speed=%v target=%v eye=%s gaze error %.1f° (gaze %v want %v)", tc.kind, speed, targetPos, eyeName, errAngle*180/math.Pi, gazeWorld, wantDir)
					}

				}

			}
		}
	}

}

func TestAlienDeathClipDuration(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []session.ActorKind{session.KindYorp, session.KindGarg} {

		d := alienDeathDuration(store, kind)
		if d <= 0.2 || d > 0.6 {
			t.Fatalf("%s death duration %.3f outside expected range", kind, d)
		}

	}

}
