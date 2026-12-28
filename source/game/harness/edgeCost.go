package gameharness

// edgeCost penalizes jumps relative to walking so routes prefer adjacent
// terrain when one exists. This is not a continuous jump trajectory model; the
// node-level planner still treats a jump as an atomic edge.
func edgeCost(action string) int {

	if action != "jump" {
		return 1
	} else {
		return 4
	}

}
