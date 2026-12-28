package gameharness

import "container/heap"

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
		if item.node != goal {
			for _, edge := range graph.neighbors[item.node] {

				next := item.steps + edgeCost(edge.action)
				if known, exists := best[edge.to]; exists && known <= next {
					continue
				}
				best[edge.to] = next
				heap.Push(queue, &planItem{node: edge.to, steps: next, placements: item.placements, parent: item, action: edge.action})

			}
		} else {
			return reconstruct(item)
		}

	}
	return rawPlan{}

}
