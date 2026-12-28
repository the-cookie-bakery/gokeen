package arena

import maths "gokeen/engine/mathematics"
import "math"
import "testing"

func TestPortalFrontFacing(t *testing.T) {

	link := portalLinkDef{
		center: maths.V3(-7, 2, 0), srcYaw: float32(math.Pi / 2),
		w: 2, h: 4,
	}
	if portalFrontFacing(maths.V3(-5, 1.5, 0), link) == false {
		t.Fatal("spawn side should render the destination view")
	}
	if portalFrontFacing(maths.V3(-9, 1.5, 0), link) == true {
		t.Fatal("backside should use the shimmer fallback")
	}
	if portalLinkHasView(maths.V3(-5, 1.5, 0), link) == false {
		t.Fatal("front-facing link should render a view")
	}
	link.exitOnly = true
	if portalLinkHasView(maths.V3(-5, 1.5, 0), link) == true {
		t.Fatal("exit-only gateway should use the shimmer fallback")
	}

}
