package fx

import maths "gokeen/engine/mathematics"
import "testing"

func TestLightningArcBuildsAdditiveSegmentsAndLight(t *testing.T) {

	sys := NewSystem(123)
	sys.LightningArc(maths.V3(0, 1, 0), maths.V3(1.2, 0.4, 0.5), 77, 0.03, 0.14)
	sys.Update(1.0 / 60.0)
	sys.Build(maths.V3(0, 1, 4), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Additive) == 0 {
		t.Fatal("lightning arc produced no additive geometry")
	}
	if len(sys.ActiveLights()) == 0 {
		t.Fatal("lightning arc produced no dynamic light")
	}

}
