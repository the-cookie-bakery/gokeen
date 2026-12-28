package elderagent

func expansionDirections(seed int64, counter int) [][2]int {

	base := [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	offset := int((uint64(seed) + uint64(counter)*3) % 4)
	out := make([][2]int, 0, len(base))
	for index := 0; index < len(base); index++ {
		out = append(out, base[(index+offset)%len(base)])
	}
	return out

}
