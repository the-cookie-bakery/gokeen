package elderagent

func directionAt(directions [][2]int, index int) [2]int {
	return directions[index%len(directions)]
}
