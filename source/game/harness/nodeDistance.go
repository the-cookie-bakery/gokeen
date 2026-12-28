package gameharness

func nodeDistance(from, to footNode) int {

	abs := func(v int) int {

		if v >= 0 {
			return v
		} else {
			return -v
		}

	}
	return abs(from.X-to.X) + abs(from.Y-to.Y)*2 + abs(from.Z-to.Z)

}
