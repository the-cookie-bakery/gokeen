package gameharness

import "math"

func jumpArcClear(from, to footNode, solid map[gridCell]bool) bool {

	steps := int(math.Max(math.Abs(float64(to.X-from.X)), math.Abs(float64(to.Z-from.Z))))
	steps *= 2
	if steps < 2 {
		steps = 2
	}
	low := from.Y
	if to.Y < low {
		low = to.Y
	}
	// Sample the arc. A tile at the immediate endpoints at foot height would
	// already be excluded by node clearance; intermediate obstacles need the
	// body to clear them. Checking two cells above the lower foot height keeps
	// the approximation conservative.
	for i := 0; i <= steps; i++ {

		t := float64(i) / float64(steps)
		arc := 4 * t * (1 - t) * 1.735
		x := float64(from.X) + t*float64(to.X-from.X)
		z := float64(from.Z) + t*float64(to.Z-from.Z)
		y := float64(low) + arc
		cx := int(math.Round(x))
		cz := int(math.Round(z))
		// At endpoint columns use actual target feet heights; mid-arc adds the
		// jump height. Any solid cell in the body's lower two cells blocks it.
		base := int(math.Floor(y + 1e-4))
		if i == 0 {
			base = from.Y
		} else if i == steps {
			base = to.Y
		}
		for _, check_y := range []int{base, base + 1} {
			if solid[gridCell{cx, check_y, cz}] == true {
				return false
			}
		}

	}
	return true

}
