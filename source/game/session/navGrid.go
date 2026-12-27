package session

import maths "gokeen/engine/mathematics"
import "container/heap"
import "math"

type navGrid struct {
	profile Profile
	nodes   []navNode
	cells   map[cellKey][]int
}

func (g *navGrid) hasNodeNear(key cellKey, y float32) bool {

	for _, idx := range g.cells[key] {
		if absf(g.nodes[idx].pos.Y-y) <= navMaxStep {
			return true
		}
	}
	return false

}

func (g *navGrid) nearestNode(pos maths.Vec3) int {

	if g == nil {
		return -1
	}
	best := -1
	best_dist := float32(math.Inf(1))
	for i := range g.nodes {

		p := g.nodes[i].pos
		dx, dz := p.X-pos.X, p.Z-pos.Z
		dy := p.Y - pos.Y
		// Strong vertical penalty keeps a ground bot from snapping onto a
		// roof or terrace directly above it.
		d := dx*dx + dz*dz + dy*dy*4
		if d < best_dist {

			best_dist = d
			best = i

		}

	}
	return best

}

func (g *navGrid) path(from, to maths.Vec3) []int {

	if (g == nil || len(g.nodes) == 0) == false {

		start := g.nearestNode(from)
		goal := g.nearestNode(to)
		if start < 0 || goal < 0 {
			return nil
		} else if start == goal {
			return []int{goal}
		} else {

			n := len(g.nodes)
			g_score := make([]float32, n)
			for i := range g_score {
				g_score[i] = float32(math.Inf(1))
			}
			came := make([]int, n)
			for i := range came {
				came[i] = -1
			}
			closed := make([]bool, n)
			open := &navHeap{}
			heap.Init(open)
			g_score[start] = 0
			heap.Push(open, navItem{index: start, f: heuristic(g.nodes[start].pos, g.nodes[goal].pos)})
			for open.Len() > 0 {

				item := heap.Pop(open).(navItem)
				if closed[item.index] == true {
					continue
				}
				if item.index == goal {

					var reversed []int
					for cur := goal; cur != -1; cur = came[cur] {
						reversed = append(reversed, cur)
					}
					for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
						reversed[i], reversed[j] = reversed[j], reversed[i]
					}
					return reversed

				}
				closed[item.index] = true
				cur := g.nodes[item.index]
				for _, ni := range cur.neighbors {

					if closed[ni] == true {
						continue
					}
					step := cur.pos.Distance(g.nodes[ni].pos)
					cost := g_score[item.index] + step
					if cost < g_score[ni] {

						g_score[ni] = cost
						came[ni] = item.index
						heap.Push(open, navItem{index: ni, f: cost + heuristic(g.nodes[ni].pos, g.nodes[goal].pos)})

					}

				}

			}
			return nil

		}

	} else {
		return nil
	}

}
