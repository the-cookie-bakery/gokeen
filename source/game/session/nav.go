package session

import (
	"container/heap"
	"math"
	"sort"

	"gokeen/engine/mathematics"
	"gokeen/engine/physics"
)

const (
	navCellSize = float32(1.0)
	navMaxStep  = float32(0.7)
	navMaxWalkY = float32(5.5)
	// A capsule's rounded bottom touches a ramp before its centre reaches the
	// ramp surface. Lift the clearance test slightly so large profiles (Garg)
	// are not rejected on every sloped cell while walls still reject them.
	navClearanceLift = float32(0.2)
)

type navNode struct {
	pos       maths.Vec3
	cellX     int
	cellZ     int
	neighbors []int
}

type cellKey struct {
	x, z int
}

type navGrid struct {
	profile Profile
	nodes   []navNode
	cells   map[cellKey][]int
}

// buildNavGrid samples the static collision mesh on a 1 m grid, keeps
// walkable surfaces that have enough capsule clearance for the profile, and
// links nearby cells whose height differs by at most a ramp-sized step. It
// naturally handles stacked surfaces such as the floor under the central
// tunnel and the tunnel roof above it.
func buildNavGrid(world *physics.Mesh, profile Profile) *navGrid {
	if world == nil || len(world.Triangles) == 0 {
		return nil
	}
	bounds := maths.EmptyAABB()
	for _, tri := range world.Triangles {
		bounds = bounds.ExpandByAABB(tri.Bounds())
	}
	if !bounds.IsValid() {
		return nil
	}
	g := &navGrid{profile: profile, cells: make(map[cellKey][]int)}
	minX, maxX := bounds.Min.X, bounds.Max.X
	minZ, maxZ := bounds.Min.Z, bounds.Max.Z
	cols := int(math.Ceil(float64((maxX - minX) / navCellSize)))
	rows := int(math.Ceil(float64((maxZ - minZ) / navCellSize)))
	if cols <= 0 || rows <= 0 {
		return nil
	}
	yStart := navMaxWalkY + 2
	yMin := bounds.Min.Y - 0.1
	for cz := 0; cz < rows; cz++ {
		z := minZ + (float32(cz)+0.5)*navCellSize
		for cx := 0; cx < cols; cx++ {
			x := minX + (float32(cx)+0.5)*navCellSize
			for _, y := range walkableSurfaces(world, x, z, yMin, yStart) {
				pos := maths.V3(x, y+0.05, z)
				clearancePos := pos.Add(maths.V3(0, navClearanceLift, 0))
				capsule := profileCapsule(profile, clearancePos)
				if len(world.CapsuleContacts(capsule)) > 0 {
					continue
				}
				idx := len(g.nodes)
				g.nodes = append(g.nodes, navNode{pos: pos, cellX: cx, cellZ: cz})
				key := cellKey{cx, cz}
				g.cells[key] = append(g.cells[key], idx)
			}
		}
	}
	for i := range g.nodes {
		n := &g.nodes[i]
		for dx := -1; dx <= 1; dx++ {
			for dz := -1; dz <= 1; dz++ {
				if dx == 0 && dz == 0 {
					continue
				}
				key := cellKey{n.cellX + dx, n.cellZ + dz}
				for _, j := range g.cells[key] {
					other := &g.nodes[j]
					if i == j || absf(other.pos.Y-n.pos.Y) > navMaxStep {
						continue
					}
					if dx != 0 && dz != 0 {
						// Do not cut diagonally across the corner of a wall.
						if !g.hasNodeNear(cellKey{n.cellX + dx, n.cellZ}, n.pos.Y) ||
							!g.hasNodeNear(cellKey{n.cellX, n.cellZ + dz}, other.pos.Y) {
							continue
						}
					}
					if !containsInt(n.neighbors, j) {
						n.neighbors = append(n.neighbors, j)
					}
				}
			}
		}
		sort.Slice(n.neighbors, func(a, b int) bool { return n.neighbors[a] < n.neighbors[b] })
	}
	return g
}

func (g *navGrid) hasNodeNear(key cellKey, y float32) bool {
	for _, idx := range g.cells[key] {
		if absf(g.nodes[idx].pos.Y-y) <= navMaxStep {
			return true
		}
	}
	return false
}

func walkableSurfaces(world *physics.Mesh, x, z, minY, maxY float32) []float32 {
	var out []float32
	originY := maxY
	for iter := 0; iter < 10 && originY > minY; iter++ {
		hit, ok := world.Raycast(maths.NewRay(mathsV3(x, originY, z), mathsV3(0, -1, 0)), originY-minY+0.1)
		if !ok {
			break
		}
		y := hit.Point.Y
		if hit.Normal.Y > 0.6 && y >= minY && y <= navMaxWalkY {
			out = append(out, y)
		}
		originY = y - 0.05
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	dedup := out[:0]
	for _, y := range out {
		if len(dedup) == 0 || absf(y-dedup[len(dedup)-1]) > 0.1 {
			dedup = append(dedup, y)
		}
	}
	return dedup
}

func (g *navGrid) nearestNode(pos maths.Vec3) int {
	if g == nil {
		return -1
	}
	best := -1
	bestDist := float32(math.Inf(1))
	for i := range g.nodes {
		p := g.nodes[i].pos
		dx, dz := p.X-pos.X, p.Z-pos.Z
		dy := p.Y - pos.Y
		// Strong vertical penalty keeps a ground bot from snapping onto a
		// roof or terrace directly above it.
		d := dx*dx + dz*dz + dy*dy*4
		if d < bestDist {
			bestDist = d
			best = i
		}
	}
	return best
}

func (g *navGrid) path(from, to maths.Vec3) []int {
	if g == nil || len(g.nodes) == 0 {
		return nil
	}
	start := g.nearestNode(from)
	goal := g.nearestNode(to)
	if start < 0 || goal < 0 {
		return nil
	}
	if start == goal {
		return []int{goal}
	}
	n := len(g.nodes)
	gScore := make([]float32, n)
	for i := range gScore {
		gScore[i] = float32(math.Inf(1))
	}
	came := make([]int, n)
	for i := range came {
		came[i] = -1
	}
	closed := make([]bool, n)
	open := &navHeap{}
	heap.Init(open)
	gScore[start] = 0
	heap.Push(open, navItem{index: start, f: heuristic(g.nodes[start].pos, g.nodes[goal].pos)})
	for open.Len() > 0 {
		item := heap.Pop(open).(navItem)
		if closed[item.index] {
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
			if closed[ni] {
				continue
			}
			step := cur.pos.Distance(g.nodes[ni].pos)
			cost := gScore[item.index] + step
			if cost < gScore[ni] {
				gScore[ni] = cost
				came[ni] = item.index
				heap.Push(open, navItem{index: ni, f: cost + heuristic(g.nodes[ni].pos, g.nodes[goal].pos)})
			}
		}
	}
	return nil
}

func heuristic(a, b maths.Vec3) float32 {
	return a.Distance(b)
}

type navItem struct {
	index int
	f     float32
}

type navHeap []navItem

func (h navHeap) Len() int           { return len(h) }
func (h navHeap) Less(i, j int) bool { return h[i].f < h[j].f }
func (h navHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *navHeap) Push(x any)        { *h = append(*h, x.(navItem)) }
func (h *navHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func profileCapsule(p Profile, pos maths.Vec3) physics.Capsule {
	return physics.NewCapsule(
		pos.Add(mathsV3(0, p.Radius, 0)),
		pos.Add(mathsV3(0, p.Height-p.Radius, 0)),
		p.Radius,
	)
}

func containsInt(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// Small wrappers keep this file terse without importing aliases everywhere.
func mathsV3(x, y, z float32) maths.Vec3 { return maths.V3(x, y, z) }
