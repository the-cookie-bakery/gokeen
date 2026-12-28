package gameharness

func footprint(node footNode, y int) [4]gridCell {
	return [4]gridCell{
		{node.X - 1, y, node.Z - 1}, {node.X, y, node.Z - 1},
		{node.X - 1, y, node.Z}, {node.X, y, node.Z},
	}
}
