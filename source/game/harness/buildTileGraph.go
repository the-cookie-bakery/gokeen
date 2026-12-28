package gameharness

import "gokeen/levels"

func buildTileGraph(level *levels.Level, extra map[gridCell]bool) *tileGraph {

	graph := &tileGraph{
		solid: make(map[gridCell]bool), nodes: make(map[footNode]bool),
		neighbors: make(map[footNode][]graphEdge),
	}
	for _, tile := range level.Tiles {

		if solidKind(tile.Kind) == false {
			continue
		}
		if cell, ok := gridCellFrom(tile.Position); ok == true {
			graph.solid[cell] = true
		}

	}
	for cell, solid := range extra {
		if solid == true {
			graph.solid[cell] = true
		}
	}
	// A character capsule centred on an integer grid corner spans four cells
	// in X/Z. A foot node therefore needs solid support in all four cells one
	// metre below and clearance in all four cells at foot and head height.
	// Requiring the full footprint prevents planners from promising bridges
	// that are only one cell wide under a centred capsule.
	for cell := range graph.solid {

		node := footNode{cell.X, cell.Y + 1, cell.Z}
		if graph.nodeClear(node, graph.solid) && graph.nodeSupported(node, graph.solid) {
			graph.nodes[node] = true
		}

	}
	for node := range graph.nodes {
		graph.neighbors[node] = graph.edgesFor(node, graph.solid)
	}
	return graph

}
