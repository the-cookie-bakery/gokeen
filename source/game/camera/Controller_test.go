package camera

import enginecamera "gokeen/engine/camera"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "testing"

func TestController_ToggleAndProjection(t *testing.T) {

	first := &FirstPersonRig{Position: maths.V3(0, 2, 0)}
	third := &ThirdPersonRig{Target: maths.V3(0, 0, 0)}
	controller := NewController(enginecamera.ModeFirstPerson, first, third)
	if controller.Mode() != enginecamera.ModeFirstPerson {
		t.Fatal("initial mode should be first person")
	}
	if controller.Toggle(0) == false {
		t.Fatal("toggle should switch to third person")
	}
	if controller.Mode() != enginecamera.ModeThirdPerson {
		t.Fatal("mode should be third person")
	}
	controller.Update(1.0)
	state := controller.State()
	if state.Eye == first.Position {
		t.Fatal("third person camera should move away from first-person eye")
	}
	controller.ApplyRequest(enginecamera.Request{
		Kind:        enginecamera.RequestCut,
		Mode:        enginecamera.ModeFirstPerson,
		Projection:  enginecamera.ProjectionOrthographic,
		OrthoHeight: 5,
	})
	ortho_state := controller.Sample(0.1)
	if ortho_state.Projection.Kind != enginecamera.ProjectionOrthographic {
		t.Fatal("projection change did not apply")
	}
	if ortho_state.Projection.OrthoHeight != 5 {
		t.Fatalf("ortho height = %v", ortho_state.Projection.OrthoHeight)
	}

}

func TestThirdPersonRig_OcclusionShortensDistance(t *testing.T) {

	mesh := physics.NewMesh([]physics.Triangle{{
		A: maths.V3(-4, 2, 2), B: maths.V3(4, 2, 2), C: maths.V3(0, 6, 2),
	}})
	rig := &ThirdPersonRig{Target: maths.V3(0, 0, 0), Yaw: 0, Distance: 6, Height: 3, Space: mesh}
	state := rig.Sample(0)
	if state.Eye.Z >= 2 {
		t.Fatalf("camera should be pulled in front of wall, eye=%v", state.Eye)
	}

}

func TestController_ShakeDecays(t *testing.T) {

	first := &FirstPersonRig{Position: maths.V3(0, 2, 0)}
	controller := NewController(enginecamera.ModeFirstPerson, first)
	controller.AddShake(0.5)
	shaken := controller.Sample(0.1)
	rest := enginecamera.State{Eye: maths.V3(0, 2, 0), Target: maths.V3(0, 2, -1), Up: maths.V3(0, 1, 0), Projection: enginecamera.DefaultPerspective()}
	if shaken.Eye == rest.Eye {
		t.Fatal("camera shake had no effect")
	}
	for i := 0; i < 200; i++ {
		controller.Sample(0.05)
	}
	settled := controller.State()
	if settled.Eye.Distance(rest.Eye) > 0.01 {
		t.Fatalf("camera shake did not decay: %v", settled.Eye)
	}

}

func TestController_FollowTarget(t *testing.T) {

	first := &FirstPersonRig{Position: maths.V3(0, 0, 0)}
	controller := NewController(enginecamera.ModeFirstPerson, first)
	target := maths.V3(10, 1, 2)
	controller.SetTargetResolver(func(source_id string) (maths.Vec3, bool) {

		if source_id == "boss" {

			return target, true
		}
		return maths.Vec3{}, false

	})
	controller.ApplyRequest(enginecamera.Request{
		Kind: enginecamera.RequestCut, Mode: enginecamera.ModeScripted,
		FollowTarget: "boss", FollowOffset: maths.V3(0, 3, 6), FollowLook: maths.V3(0, 1, 0),
	})
	state := controller.Sample(0.1)
	if state.Eye != target.Add(maths.V3(0, 3, 6)) || state.Target != target.Add(maths.V3(0, 1, 0)) {
		t.Fatalf("follow state = %+v", state)
	}
	target = maths.V3(20, 1, 2)
	state = controller.Sample(0.1)
	if state.Eye != target.Add(maths.V3(0, 3, 6)) {
		t.Fatalf("follow target did not track: %+v", state.Eye)
	}

}
