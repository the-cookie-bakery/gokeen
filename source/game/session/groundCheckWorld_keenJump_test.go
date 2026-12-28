package session

import "testing"

func TestKeenLandsAtFloorContact(t *testing.T) {

	world := flatWorld()
	const dt = 1.0 / 120
	for _, x := range []float32{2, 0} { // triangle interior and shared edge

		a := &Actor{Kind: KindKeen, Grounded: true, Position: mathsV3(x, 0, 0)}
		for i := 0; i < 120; i++ {

			stepActorMovement(world, a, mathsV3(0, 0, 0), i == 0, false, dt)
			if a.Grounded == true {
				if i < 85 || absf(a.Position.Y) > .003 || a.Velocity.Y != 0 {
					t.Fatalf("x=%v: landing at tick %d y=%v vy=%v", x, i, a.Position.Y, a.Velocity.Y)
				}
			} else if i > 90 || (i > 65 && a.Velocity.Y > -4) {
				t.Fatalf("x=%v: interrupted fall at tick %d y=%v vy=%v", x, i, a.Position.Y, a.Velocity.Y)
			}

		}

	}

}
