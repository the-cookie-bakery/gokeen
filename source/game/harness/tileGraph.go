package gameharness

import "gokeen/levels"
import "math"
import "sort"

type tileGraph struct {
	solid     map[gridCell]bool
	nodes     map[footNode]bool
	neighbors map[footNode][]graphEdge
}

func (g *tileGraph) footprintFree(x, y, z int) bool {
	return g.solid[gridCell{x, y, z}] == false && g.solid[gridCell{x, y + 1, z}] == false
}

func (g *tileGraph) nodeSupported(node footNode, solid map[gridCell]bool) bool {

	for _, cell := range footprint(node, node.Y-1) {
		if solid[cell] == false {
			return false
		}
	}
	return true

}

func (g *tileGraph) nodeClear(node footNode, solid map[gridCell]bool) bool {

	for _, offset := range []int{0, 1} {
		for _, cell := range footprint(node, node.Y+offset) {
			if solid[cell] == true {
				return false
			}
		}
	}
	return true

}

func (g *tileGraph) edgesFor(node footNode, solid map[gridCell]bool) []graphEdge {

	var edges []graphEdge
	seen := make(map[footNode]bool)
	add := func(target footNode, action string) {

		if target == node || seen[target] || g.nodes[target] == false {
			return
		}
		seen[target] = true
		edges = append(edges, graphEdge{to: target, action: action})

	}
	for dx := -1; dx <= 1; dx++ {
		for dz := -1; dz <= 1; dz++ {

			if dx == 0 && dz == 0 {
				continue
			}
			// Cardinally adjacent edges only. A diagonal move between two
			// single-cell supports would cut across unsupported corner cells.
			if dx != 0 && dz != 0 {
				continue
			}
			x, z := node.X+dx, node.Z+dz
			for _, dy := range []int{0, 1, -1} {

				target := footNode{x, node.Y + dy, z}
				if g.nodes[target] == false {
					continue
				}
				switch dy {

				case 0:
					add(target, "walk")

				case 1:
					add(target, "jump")

				case -1:
					add(target, "drop")

				}

			}

		}
	}
	// Jump across gaps and low obstacles. This is intentionally conservative:
	// intermediate columns must leave two cells of head clearance above the
	// higher endpoint. Full kinematic path following is the session adapter's
	// responsibility; no pogo-only height appears here.
	for dx := -maxJumpReach; dx <= maxJumpReach; dx++ {
		for dz := -maxJumpReach; dz <= maxJumpReach; dz++ {

			if dx == 0 && dz == 0 {
				continue
			}
			chebyshev := dx
			if chebyshev < 0 {
				chebyshev = -chebyshev
			}
			if dz < 0 {
				if -dz > chebyshev {
					chebyshev = -dz
				}
			} else if dz > chebyshev {
				chebyshev = dz
			}
			if chebyshev <= 1 {
				continue
			}
			x, z := node.X+dx, node.Z+dz
			for dy := -maxDrop; dy <= maxJumpRise; dy++ {

				target := footNode{x, node.Y + dy, z}
				if g.nodes[target] == false {
					continue
				}
				if jumpArcClear(node, target, solid) == true {
					add(target, "jump")
				}

			}

		}
	}
	sort.Slice(edges, func(i, j int) bool {

		if edges[i].action == edges[j].action {

			if edges[i].to.Y == edges[j].to.Y {

				if edges[i].to.X == edges[j].to.X {
					return edges[i].to.Z < edges[j].to.Z
				} else {
					return edges[i].to.X < edges[j].to.X

				}
			} else {
				return edges[i].to.Y < edges[j].to.Y

			}
		} else {
			return edges[i].action < edges[j].action
		}

	})
	return edges

}

// nearestNode finds a walkable node near a loose position. It prefers the same
// height and then horizontal distance.
func (g *tileGraph) nearestNode(position levels.Vec3) (footNode, bool) {

	best := footNode{}
	best_score := math.Inf(1)
	found := false
	for node := range g.nodes {

		dx := float64(node.X) - float64(position[0])
		dz := float64(node.Z) - float64(position[2])
		horizontal := math.Hypot(dx, dz)
		if horizontal > 1.1 {
			continue
		}
		dy := math.Abs(float64(node.Y) - float64(position[1]))
		if dy > 1.6 {
			continue
		}
		score := horizontal + dy*2
		if score < best_score || (score == best_score && (node.Y < best.Y || (node.Y == best.Y && (node.X < best.X || (node.X == best.X && node.Z < best.Z))))) {

			best = node
			best_score = score
			found = true

		}

	}
	return best, found

}

// components labels connected foot nodes with a deterministic traversal.
func (g *tileGraph) components() map[footNode]int {

	labels := make(map[footNode]int, len(g.nodes))
	keys := make([]footNode, 0, len(g.nodes))
	for node := range g.nodes {
		keys = append(keys, node)
	}
	sort.Slice(keys, func(i, j int) bool {

		if keys[i].X == keys[j].X {
			if keys[i].Y == keys[j].Y {
				return keys[i].Z < keys[j].Z
			} else {

				return keys[i].Y < keys[j].Y
			}
		} else {
			return keys[i].X < keys[j].X
		}

	})
	next := 0
	for _, start := range keys {

		if _, exists := labels[start]; exists == true {
			continue
		}
		next++
		queue := []footNode{start}
		labels[start] = next
		for len(queue) > 0 {

			current := queue[0]
			queue = queue[1:]
			for _, edge := range g.neighbors[current] {
				if _, exists := labels[edge.to]; exists == false {

					labels[edge.to] = next
					queue = append(queue, edge.to)

				}
			}

		}

	}
	return labels

}
