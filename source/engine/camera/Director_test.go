package camera

import maths "gokeen/engine/mathematics"
import "testing"

func TestDirector_Blend(t *testing.T) {

	initial := DefaultState()
	director := NewDirector(initial, ModeFirstPerson)
	target := initial
	target.Eye = maths.V3(10, 0, 0)
	target.Target = maths.V3(10, 0, -1)
	director.Apply(Request{Kind: RequestBlend, Mode: ModeThirdPerson, State: target, Duration: 1, Easing: "smoothstep"})
	if director.Mode() != ModeThirdPerson {
		t.Fatalf("mode = %q", director.Mode())
	}
	director.Update(0.5)
	half := director.State()
	if half.Eye.X <= 0 || half.Eye.X >= 10 {
		t.Fatalf("mid blend eye = %v", half.Eye)
	}
	director.Update(0.6)
	if director.Blending() == true {
		t.Fatal("blend should complete")
	}
	if director.State().Eye.X != 10 {
		t.Fatalf("final eye = %v", director.State().Eye)
	}

}

func TestProjection_OrthographicAndPerspective(t *testing.T) {

	perspective := DefaultPerspective().Matrix(16.0 / 9.0)
	ortho := Projection{Kind: ProjectionOrthographic, OrthoHeight: 4, Near: 0.1, Far: 100}.Matrix(16.0 / 9.0)
	if perspective == (maths.Mat4{}) || ortho == (maths.Mat4{}) {
		t.Fatal("projection matrix should not be zero")
	}
	identity := maths.M4Identity()
	if perspective == identity || ortho == identity {
		t.Fatal("projection matrix should not be identity")
	}

}
