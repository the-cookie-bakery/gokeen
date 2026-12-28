package elderagent

// islandCells returns a square ground platform of size 2, 3, or 4 cells wide.
// The core four cells around the node (x-1..x, z-1..z) are always included, so
// a capsule centred on the landing node has full support on every size.
func islandCells(node_x, node_z, cell_y, size int) [][3]int {

	if size < 2 {
		size = 2
	}
	min_offset := -(size / 2)
	cells := make([][3]int, 0, size*size)
	for x := min_offset; x < min_offset+size; x++ {
		for z := min_offset; z < min_offset+size; z++ {
			cells = append(cells, [3]int{node_x + x, cell_y, node_z + z})
		}
	}
	return cells

}
