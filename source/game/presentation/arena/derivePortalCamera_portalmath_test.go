package arena

import maths "gokeen/engine/mathematics"
import "math"
import "testing"

func TestPortalTransformSwapsApertureToExitFacing(t *testing.T) {
	// Entering the left door (facing -X) while moving +X emerges facing +X.
	srcYaw := float32(-math.Pi / 2)
	dstYaw := float32(math.Pi / 2)
	inward := maths.V3(1, 0, 0) // player movement into the source door
	out := transformPortalVector(inward, srcYaw, dstYaw)
	if out.Distance(maths.V3(1, 0, 0)) > 1e-4 {
		t.Fatalf("forward through portal = %v, want +X", out)
	}
	up := transformPortalVector(maths.V3(0, 1, 0), srcYaw, dstYaw)
	if up.Distance(maths.V3(0, 1, 0)) > 1e-4 {
		t.Fatalf("up through portal = %v", up)
	}
	// A viewer standing in front of the source (on -X) maps behind the exit.
	eye := maths.V3(-5, 2.75, 0)
	center := maths.V3(-1, 1.5, 0)
	exitOrigin := maths.V3(3, 1.5, 0)
	vEye := exitOrigin.Add(transformPortalVector(eye.Sub(center), srcYaw, dstYaw))
	if math.Abs(float64(vEye.X-(-1))) > 1e-4 {
		t.Fatalf("virtual eye x = %v, want -1 (behind exit gateway)", vEye.X)
	}

}

func TestPortalExitCameraSitsAtKeenEyeHeight(t *testing.T) {

	const keenEyeHeight = float32(2.75)
	srcYaw, dstYaw := float32(-math.Pi/2), float32(math.Pi/2)
	srcCenter := maths.V3(-1, 2, 0) // 4m-tall door grounded at y=0
	exitFeet := maths.V3(3, 0, 0)
	viewerEye := maths.V3(-5, keenEyeHeight, 0)
	gateway := portalExitOrigin(exitFeet, 4)
	vEye := gateway.Add(transformPortalVector(viewerEye.Sub(srcCenter), srcYaw, dstYaw))
	if math.Abs(float64(vEye.Y-(exitFeet.Y+keenEyeHeight))) > 1e-4 {
		t.Fatalf("virtual exit camera y = %v, want Keen eye height %v", vEye.Y, exitFeet.Y+keenEyeHeight)
	}

}

func TestPortalViewClipPlaneKeepsGeometryInFrontOfExit(t *testing.T) {

	parent := portalCameraPose{
		eye: maths.V3(-5, 2.75, 0), aim: maths.V3(1, 0, 0), up: maths.V3(0, 1, 0),
		right: maths.V3(0, 0, 1), near: 0.05,
	}
	link := portalLinkDef{
		center: maths.V3(-1, 2, 0), srcYaw: float32(-math.Pi / 2),
		exitCenter: maths.V3(3, 2, 0), dstYaw: float32(math.Pi / 2),
		w: 2, h: 4,
	}
	cam := derivePortalCamera(parent, link, 16.0/9.0)
	if cam.near != 0.05 {
		t.Fatalf("portal near plane changed with viewer distance: %v", cam.near)
	}
	plane := cam.clipPlane
	front := maths.V3(4, 2, 0) // 1m beyond exit in +X
	behind := maths.V3(2, 2, 0)
	if d := plane[0]*front.X + plane[1]*front.Y + plane[2]*front.Z + plane[3]; d < 0 {
		t.Fatalf("geometry in front of gateway was clipped: %v", d)
	}
	if d := plane[0]*behind.X + plane[1]*behind.Y + plane[2]*behind.Z + plane[3]; d >= 0 {
		t.Fatalf("geometry behind gateway was not clipped: %v", d)
	}

}

func TestApertureModelPlacesQuadOnDoorPlane(t *testing.T) {

	center := maths.V3(2, 1.5, -3)
	yaw := float32(math.Pi / 2) // plane normal +X, right +Z
	m := apertureModel(center, yaw, 2, 4)
	if p := m.TransformPoint(maths.V3(0, 0, 0)); p.Distance(center) > 1e-4 {
		t.Fatalf("quad centre = %v want %v", p, center)
	}
	if p := m.TransformPoint(maths.V3(0.5, 0, 0)); math.Abs(float64(p.Z-(center.Z+1))) > 1e-4 {
		t.Fatalf("right edge = %v", p)
	}
	if p := m.TransformPoint(maths.V3(0, 0.5, 0)); math.Abs(float64(p.Y-(center.Y+2))) > 1e-4 {
		t.Fatalf("top edge = %v", p)
	}

}
