package session

import "gokeen/game/components"

// elevatorRouteEqual reports whether two elevator definitions share geometry
// and waypoint routes, allowing runtime state to be preserved on live patches.
func elevatorRouteEqual(a, b components.Elevator) bool {

	if (a.Size != b.Size || len(a.Points) != len(b.Points)) == false {

		for i := range a.Points {
			if a.Points[i] != b.Points[i] {

				return false
			}
		}
		return true

	} else {
		return false
	}

}
