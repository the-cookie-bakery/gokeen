package animations

import maths "gokeen/engine/mathematics"
import "math"
import "testing"

func TestBlendLocalInterpolatesAndHandlesMismatch(t *testing.T) {

	a := []maths.Transform{
		{Position: maths.V3(0, 0, 0), Rotation: maths.QIdentity(), Scale: maths.V3(1, 1, 1)},
		{Position: maths.V3(1, 0, 0), Rotation: maths.QFromAxisAngle(maths.V3(0, 1, 0), 0), Scale: maths.V3(1, 1, 1)},
	}
	b := []maths.Transform{
		{Position: maths.V3(2, 4, 0), Rotation: maths.QFromAxisAngle(maths.V3(0, 1, 0), maths.Pi/2), Scale: maths.V3(2, 2, 2)},
		{Position: maths.V3(1, 2, 0), Rotation: maths.QFromAxisAngle(maths.V3(0, 1, 0), maths.Pi/2), Scale: maths.V3(1, 1, 1)},
	}
	mid := BlendLocal(a, b, 0.5)
	if len(mid) != 2 {
		t.Fatalf("blend length: %d", len(mid))
	}
	if math.Abs(float64(mid[0].Position.Y-2)) > 1e-4 || math.Abs(float64(mid[0].Scale.X-1.5)) > 1e-4 {
		t.Fatalf("blend interpolation wrong: %+v", mid[0])
	}
	// Halfway between identity and a 90 degree yaw should be 45 degrees.
	if math.Abs(float64(mid[0].Rotation.W)-math.Cos(math.Pi/8)) > 1e-4 {
		t.Fatalf("slerp halfway wrong: %+v", mid[0].Rotation)
	}
	short := BlendLocal(a[:1], b, 0.5)
	if len(short) != 2 {
		t.Fatalf("mismatched blend length: %d", len(short))
	}

}

func TestSmoothStepAndBoneHelpers(t *testing.T) {

	if SmoothStep(0) != 0 || SmoothStep(1) != 1 || math.Abs(float64(SmoothStep(0.5)-0.5)) > 1e-6 {
		t.Fatal("smoothstep endpoints/center wrong")
	}
	sk := &Skeleton{Bones: []Bone{{Name: "Root"}, {Name: "Hand"}}}
	if BoneIndex(sk, "Hand") != 1 || BoneIndex(sk, "Missing") != -1 {
		t.Fatal("bone lookup wrong")
	}
	local := []maths.Transform{{Rotation: maths.QIdentity()}, {Rotation: maths.QIdentity()}}
	OffsetBoneRotation(local, 1, maths.QFromAxisAngle(maths.V3(1, 0, 0), maths.Pi/2), 1)
	got := local[1].Rotation.Rotate(maths.V3(0, 0, -1))
	if math.Abs(float64(got.Y-1)) > 1e-4 {
		t.Fatalf("rotation offset wrong: %+v", got)
	}

}
