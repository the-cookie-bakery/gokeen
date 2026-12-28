package gameharness

import "container/heap"
import "fmt"
import "math"
import "sort"

import "gokeen/levels"

// The planner uses the same tile-grid collision convention as authored levels:
// a solid tile at integer cell (x,y,z) occupies [x,x+1] x [y,y+1] x [z,z+1].
// Feet positions are integer ground heights. Jump edges cover ordinary Keen
// run-up jumps without a pogo stick. Geometry instances are rejected because a
// tile-only planner must not claim routes through arbitrary collision meshes.

const (
	maxJumpReach = 3 // cells horizontally, run-up jump without pogo
	maxJumpRise  = 1 // feet may land at most one metre above takeoff
	maxDrop      = 3 // conservative drop depth represented by an edge
)

type gridCell struct{ X, Y, Z int }
type footNode struct{ X, Y, Z int }

type tileGraph struct {
	solid     map[gridCell]bool
	nodes     map[footNode]bool
	neighbors map[footNode][]graphEdge
}

type graphEdge struct {
	to     footNode
	action string
}

func solidKind(kind string) bool {
	switch kind {
	case "floor", "wall", "high", "cover", "tunnel", "ramp", "platform":
		return true
	}
	return false
}

func cellOf(value float32) (int, bool) {
	rounded := math.Round(float64(value))
	if math.Abs(float64(value)-rounded) > 0.001 {
		return 0, false
	}
	return int(rounded), true
}

func gridCellFrom(position levels.Vec3) (gridCell, bool) {
	x, okX := cellOf(position[0])
	y, okY := cellOf(position[1])
	z, okZ := cellOf(position[2])
	return gridCell{x, y, z}, okX && okY && okZ
}

func buildTileGraph(level *levels.Level, extra map[gridCell]bool) *tileGraph {
	graph := &tileGraph{
		solid: make(map[gridCell]bool), nodes: make(map[footNode]bool),
		neighbors: make(map[footNode][]graphEdge),
	}
	for _, tile := range level.Tiles {
		if solidKind(tile.Kind) == false {
			continue
		}
		if cell, ok := gridCellFrom(tile.Position); ok {
			graph.solid[cell] = true
		}
	}
	for cell, solid := range extra {
		if solid {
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

func (g *tileGraph) footprintFree(x, y, z int) bool {
	return g.solid[gridCell{x, y, z}] == false && g.solid[gridCell{x, y + 1, z}] == false
}

func footprint(node footNode, y int) [4]gridCell {
	return [4]gridCell{
		{node.X - 1, y, node.Z - 1}, {node.X, y, node.Z - 1},
		{node.X - 1, y, node.Z}, {node.X, y, node.Z},
	}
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
			if solid[cell] {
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
		if edges[i].action != edges[j].action {
			return edges[i].action < edges[j].action
		}
		if edges[i].to.Y != edges[j].to.Y {
			return edges[i].to.Y < edges[j].to.Y
		}
		if edges[i].to.X != edges[j].to.X {
			return edges[i].to.X < edges[j].to.X
		}
		return edges[i].to.Z < edges[j].to.Z
	})
	return edges
}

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
		for _, checkY := range []int{base, base + 1} {
			if solid[gridCell{cx, checkY, cz}] {
				return false
			}
		}
	}
	return true
}

func nodeDistance(from, to footNode) int {
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	return abs(from.X-to.X) + abs(from.Y-to.Y)*2 + abs(from.Z-to.Z)
}

// nearestNode finds a walkable node near a loose position. It prefers the same
// height and then horizontal distance.
func (g *tileGraph) nearestNode(position levels.Vec3) (footNode, bool) {
	best := footNode{}
	bestScore := math.Inf(1)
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
		if score < bestScore || (score == bestScore && (node.Y < best.Y || (node.Y == best.Y && (node.X < best.X || (node.X == best.X && node.Z < best.Z))))) {
			best = node
			bestScore = score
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
		if keys[i].X != keys[j].X {
			return keys[i].X < keys[j].X
		}
		if keys[i].Y != keys[j].Y {
			return keys[i].Y < keys[j].Y
		}
		return keys[i].Z < keys[j].Z
	})
	next := 0
	for _, start := range keys {
		if _, exists := labels[start]; exists {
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

type planItem struct {
	node            footNode
	placements      int
	steps           int
	index           int
	parent          *planItem
	action          string
	placementsAdded []Placement
	floors          map[gridCell]bool
}

type planQueue []*planItem

func (q planQueue) Len() int { return len(q) }
func (q planQueue) Less(i, j int) bool {
	qi, qj := q[i], q[j]
	if qi.placements != qj.placements {
		return qi.placements < qj.placements
	}
	if qi.steps != qj.steps {
		return qi.steps < qj.steps
	}
	if qi.node.X != qj.node.X {
		return qi.node.X < qj.node.X
	}
	if qi.node.Y != qj.node.Y {
		return qi.node.Y < qj.node.Y
	}
	return qi.node.Z < qj.node.Z
}
func (q planQueue) Swap(i, j int)   { q[i], q[j] = q[j], q[i]; q[i].index = i; q[j].index = j }
func (q *planQueue) Push(value any) { *q = append(*q, value.(*planItem)) }
func (q *planQueue) Pop() any {
	old := *q
	last := old[len(old)-1]
	*q = old[:len(old)-1]
	return last
}

type rawPlan struct {
	found      bool
	steps      []PathStep
	placements []Placement
}

// findRawPath plans on the effective level. In build mode it may add a floor
// under an otherwise empty adjacent column; those placements are returned and
// never installed by this function.
func (w *World) findRawPath(level *levels.Level, fromPosition, toPosition levels.Vec3, build bool, maxPlacements int) (rawPlan, error) {
	if len(level.Geometry) > 0 {
		return rawPlan{}, fmt.Errorf("tile-grid planner does not model geometry instances")
	}
	graph := buildTileGraph(level, nil)
	start, ok := graph.nearestNode(fromPosition)
	if ok == false {
		return rawPlan{}, fmt.Errorf("no walkable start near %v", fromPosition)
	}
	goal, ok := graph.nearestNode(toPosition)
	if ok == false {
		return rawPlan{}, fmt.Errorf("no walkable target near %v", toPosition)
	}
	if build == false {
		return searchGraph(graph, start, goal, false, 0), nil
	}
	if maxPlacements <= 0 {
		maxPlacements = 12
	}
	return searchGraphWithBuilding(graph, start, goal, maxPlacements), nil
}

func searchGraph(graph *tileGraph, start, goal footNode, _ bool, _ int) rawPlan {
	queue := &planQueue{}
	heap.Init(queue)
	best := map[footNode]int{start: 0}
	heap.Push(queue, &planItem{node: start})
	for queue.Len() > 0 {
		item := heap.Pop(queue).(*planItem)
		if item.steps != best[item.node] {
			continue
		}
		if item.node == goal {
			return reconstruct(item)
		}
		for _, edge := range graph.neighbors[item.node] {
			next := item.steps + edgeCost(edge.action)
			if known, exists := best[edge.to]; exists && known <= next {
				continue
			}
			best[edge.to] = next
			heap.Push(queue, &planItem{node: edge.to, steps: next, placements: item.placements, parent: item, action: edge.action})
		}
	}
	return rawPlan{}
}

type buildKey struct {
	node       footNode
	placements int
	floors     string
}

func searchGraphWithBuilding(graph *tileGraph, start, goal footNode, maxPlacements int) rawPlan {
	queue := &planQueue{}
	heap.Init(queue)
	best := map[buildKey]int{{start, 0, ""}: 0}
	heap.Push(queue, &planItem{node: start, floors: make(map[gridCell]bool)})
	for queue.Len() > 0 {
		item := heap.Pop(queue).(*planItem)
		key := buildKey{item.node, item.placements, floorSignature(item.floors)}
		if item.steps != best[key] {
			continue
		}
		if item.node == goal {
			return reconstruct(item)
		}
		// Existing walking, jumping and dropping edges.
		for _, edge := range graph.neighbors[item.node] {
			if item.node.Y-edge.to.Y > maxDrop {
				continue
			}
			next := item.steps + edgeCost(edge.action)
			nextKey := buildKey{edge.to, item.placements, floorSignature(item.floors)}
			if known, exists := best[nextKey]; exists && known <= next {
				continue
			}
			best[nextKey] = next
			heap.Push(queue, &planItem{node: edge.to, steps: next, placements: item.placements, parent: item, action: edge.action, floors: item.floors})
		}
		// Add enough floors under an adjacent grid corner to support the full
		// four-cell capsule footprint at the same foot height. This is the
		// bridge primitive used by build mode.
		for dx := -1; dx <= 1; dx++ {
			for dz := -1; dz <= 1; dz++ {
				if dx == 0 && dz == 0 {
					continue
				}
				if dx != 0 && dz != 0 {
					continue
				}
				x, z := item.node.X+dx, item.node.Z+dz
				y := item.node.Y
				target := footNode{x, y, z}
				if graph.nodes[target] == true {
					// A virtual bridge segment can connect back onto an existing
					// surface at no additional placement cost.
					next := item.steps + 1
					nextKey := buildKey{target, item.placements, floorSignature(item.floors)}
					if known, exists := best[nextKey]; exists && known <= next {
						continue
					}
					best[nextKey] = next
					heap.Push(queue, &planItem{node: target, steps: next, placements: item.placements, parent: item, action: "walk", floors: item.floors})
					continue
				}
				solid := make(map[gridCell]bool, len(graph.solid)+len(item.floors))
				for cell := range graph.solid {
					solid[cell] = true
				}
				for cell := range item.floors {
					solid[cell] = true
				}
				if graph.nodeClear(target, solid) == false {
					continue
				}
				var added []Placement
				newFloors := make(map[gridCell]bool, len(item.floors)+4)
				for cell := range item.floors {
					newFloors[cell] = true
				}
				for _, cell := range footprint(target, y-1) {
					if solid[cell] {
						continue
					}
					added = append(added, Placement{Kind: "floor", Position: levels.Vec3{float32(cell.X), float32(cell.Y), float32(cell.Z)}})
					newFloors[cell] = true
				}
				if len(newFloors) > maxPlacements {
					continue
				}
				if len(added) == 0 {
					// Previous bridge segments already completed this virtual
					// footprint, so stepping onto it costs no new placements.
					next := item.steps + 1
					nextKey := buildKey{target, item.placements, floorSignature(item.floors)}
					if known, exists := best[nextKey]; exists && known <= next {
						continue
					}
					best[nextKey] = next
					heap.Push(queue, &planItem{node: target, steps: next, placements: item.placements, parent: item, action: "walk", floors: item.floors})
					continue
				}
				next := item.steps + 1
				placements := len(newFloors)
				nextKey := buildKey{target, placements, floorSignature(newFloors)}
				if known, exists := best[nextKey]; exists && known <= next {
					continue
				}
				best[nextKey] = next
				heap.Push(queue, &planItem{node: target, steps: next, placements: placements, parent: item, action: "place_floor", placementsAdded: added, floors: newFloors})
			}
		}
	}
	return rawPlan{}
}

func reconstruct(item *planItem) rawPlan {
	var chain []*planItem
	for current := item; current != nil && current.parent != nil; current = current.parent {
		chain = append(chain, current)
	}
	result := rawPlan{found: true}
	for i := len(chain) - 1; i >= 0; i-- {
		step := chain[i]
		result.steps = append(result.steps, PathStep{
			Action: step.action,
			To:     levels.Vec3{float32(step.node.X), float32(step.node.Y), float32(step.node.Z)},
		})
		if len(step.placementsAdded) > 0 {
			result.placements = append(result.placements, step.placementsAdded...)
		}
	}
	return result
}

// edgeCost penalizes jumps relative to walking so routes prefer adjacent
// terrain when one exists. This is not a continuous jump trajectory model; the
// node-level planner still treats a jump as an atomic edge.
func edgeCost(action string) int {
	if action == "jump" {
		return 4
	}
	return 1
}

func floorSignature(floors map[gridCell]bool) string {
	if len(floors) == 0 {
		return ""
	}
	cells := make([]gridCell, 0, len(floors))
	for cell := range floors {
		if floors[cell] {
			cells = append(cells, cell)
		}
	}
	sort.Slice(cells, func(i, j int) bool {
		if cells[i].X != cells[j].X {
			return cells[i].X < cells[j].X
		}
		if cells[i].Y != cells[j].Y {
			return cells[i].Y < cells[j].Y
		}
		return cells[i].Z < cells[j].Z
	})
	out := ""
	for _, cell := range cells {
		out += fmt.Sprintf("%d,%d,%d;", cell.X, cell.Y, cell.Z)
	}
	return out
}
