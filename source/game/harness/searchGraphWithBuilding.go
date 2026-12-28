package gameharness

import "gokeen/levels"
import "container/heap"

func searchGraphWithBuilding(graph *tileGraph, start, goal footNode, max_placements int) rawPlan {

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
		if item.node != goal {
			// Existing walking, jumping and dropping edges.
			for _, edge := range graph.neighbors[item.node] {

				if item.node.Y-edge.to.Y > maxDrop {
					continue
				}
				next := item.steps + edgeCost(edge.action)
				next_key := buildKey{edge.to, item.placements, floorSignature(item.floors)}
				if known, exists := best[next_key]; exists && known <= next {
					continue
				}
				best[next_key] = next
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
						next_key := buildKey{target, item.placements, floorSignature(item.floors)}
						if known, exists := best[next_key]; exists && known <= next {
							continue
						}
						best[next_key] = next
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
					new_floors := make(map[gridCell]bool, len(item.floors)+4)
					for cell := range item.floors {
						new_floors[cell] = true
					}
					for _, cell := range footprint(target, y-1) {

						if solid[cell] == true {
							continue
						}
						added = append(added, Placement{Kind: "floor", Position: levels.Vec3{float32(cell.X), float32(cell.Y), float32(cell.Z)}})
						new_floors[cell] = true

					}
					if len(new_floors) > max_placements {
						continue
					}
					if len(added) == 0 {
						// Previous bridge segments already completed this virtual
						// footprint, so stepping onto it costs no new placements.
						next := item.steps + 1
						next_key := buildKey{target, item.placements, floorSignature(item.floors)}
						if known, exists := best[next_key]; exists && known <= next {
							continue
						}
						best[next_key] = next
						heap.Push(queue, &planItem{node: target, steps: next, placements: item.placements, parent: item, action: "walk", floors: item.floors})
						continue

					}
					next := item.steps + 1
					placements := len(new_floors)
					next_key := buildKey{target, placements, floorSignature(new_floors)}
					if known, exists := best[next_key]; exists && known <= next {
						continue
					}
					best[next_key] = next
					heap.Push(queue, &planItem{node: target, steps: next, placements: placements, parent: item, action: "place_floor", placementsAdded: added, floors: new_floors})

				}
			}

		} else {
			return reconstruct(item)
		}

	}
	return rawPlan{}

}
