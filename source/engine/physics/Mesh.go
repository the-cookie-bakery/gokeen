package physics

import maths "gokeen/engine/mathematics"
import "math"
import "sort"

type Mesh struct {
	Triangles []Triangle
	nodes     []bvhNode
	order     []int
	root      int
}

func NewMesh(triangles []Triangle) *Mesh {

	m := &Mesh{
		Triangles: append([]Triangle(nil), triangles...),
		order:     make([]int, len(triangles)),
	}
	for i := range m.order {
		m.order[i] = i
	}
	if len(m.Triangles) > 0 {
		m.root = m.build(0, len(m.order))
	} else {
		m.root = -1
	}
	return m

}

func (m *Mesh) TriangleCount() int {
	return len(m.Triangles)
}

func (m *Mesh) NodeCount() int {
	return len(m.nodes)
}

func (m *Mesh) build(start, end int) int {

	node_index := len(m.nodes)
	m.nodes = append(m.nodes, bvhNode{start: start, count: end - start, left: -1, right: -1})
	node := &m.nodes[node_index]
	node.bounds = maths.EmptyAABB()
	for i := start; i < end; i++ {
		node.bounds = node.bounds.ExpandByAABB(m.Triangles[m.order[i]].Bounds())
	}
	if end-start > leafSize {

		extent := node.bounds.Size()
		axis := 0
		if extent.Y > extent.X && extent.Y >= extent.Z {
			axis = 1
		} else if extent.Z > extent.X && extent.Z >= extent.Y {
			axis = 2
		}
		mid := (start + end) / 2
		sort.Slice(m.order[start:end], func(i, j int) bool {

			a := m.Triangles[m.order[start+i]].Centroid()
			b := m.Triangles[m.order[start+j]].Centroid()
			return component(a, axis) < component(b, axis)

		})
		left := m.build(start, mid)
		right := m.build(mid, end)
		m.nodes[node_index].left = left
		m.nodes[node_index].right = right
		m.nodes[node_index].count = 0
		return node_index

	} else {
		return node_index
	}

}

func (m *Mesh) Raycast(ray maths.Ray, max_dist float32) (Hit, bool) {

	if (m == nil || m.root < 0) == false {

		var best Hit
		best.Distance = max_dist
		found := false
		m.raycastNode(m.root, ray, max_dist, &best, &found)
		return best, found

	} else {
		return Hit{}, false
	}

}

func (m *Mesh) raycastNode(node_index int, ray maths.Ray, max_dist float32, best *Hit, found *bool) {

	node := &m.nodes[node_index]
	dist, _, ok := ray.IntersectAABB(node.bounds)
	if ok == false || dist > max_dist {
		return
	}
	if node.count > 0 {

		for i := 0; i < node.count; i++ {

			idx := m.order[node.start+i]
			tri := m.Triangles[idx]
			t, hit := triangleIntersect(ray, tri, best.Distance)
			if hit == true {

				best.Distance = t
				best.Point = ray.At(t)
				best.Normal = tri.Normal()
				best.TriangleIndex = idx
				*found = true

			}

		}
		return

	}
	if node.left >= 0 {
		m.raycastNode(node.left, ray, best.Distance, best, found)
	}
	if node.right >= 0 {
		m.raycastNode(node.right, ray, best.Distance, best, found)
	}

}

func (m *Mesh) OverlapSphere(center maths.Vec3, radius float32) []Triangle {

	if (m == nil || m.root < 0) == false {

		var out []Triangle
		query := maths.AxisAlignedBoundingBox{Min: center.Sub(maths.V3(radius, radius, radius)), Max: center.Add(maths.V3(radius, radius, radius))}
		m.overlapNode(m.root, query, center, radius, &out)
		return out

	} else {
		return nil
	}

}

func (m *Mesh) overlapNode(node_index int, query maths.AxisAlignedBoundingBox, center maths.Vec3, radius float32, out *[]Triangle) {

	node := &m.nodes[node_index]
	if node.bounds.Intersects(query) == false {
		return
	}
	if node.count > 0 {

		for i := 0; i < node.count; i++ {

			tri := m.Triangles[m.order[node.start+i]]
			if _, d := pointTriangleDistance(center, tri.A, tri.B, tri.C); d <= radius {
				*out = append(*out, tri)
			}

		}
		return

	}
	if node.left >= 0 {
		m.overlapNode(node.left, query, center, radius, out)
	}
	if node.right >= 0 {
		m.overlapNode(node.right, query, center, radius, out)
	}

}

func (m *Mesh) CapsuleContacts(c Capsule) []Contact {

	if (m == nil || m.root < 0) == false {

		query := c.Bounds()
		var out []Contact
		m.capsuleNode(m.root, query, c, &out)
		return out

	} else {
		return nil
	}

}

func (m *Mesh) capsuleNode(node_index int, query maths.AxisAlignedBoundingBox, c Capsule, out *[]Contact) {

	node := &m.nodes[node_index]
	if node.bounds.Intersects(query) == false {
		return
	}
	if node.count > 0 {

		for i := 0; i < node.count; i++ {

			idx := m.order[node.start+i]
			tri := m.Triangles[idx]
			best_depth := float32(0)
			var best Contact
			samples := capsuleSamples(c)
			for _, p := range samples {

				q, dist := pointTriangleDistance(p, tri.A, tri.B, tri.C)
				if dist >= c.Radius {
					continue
				}
				depth := c.Radius - dist
				if depth <= best_depth {
					continue
				}
				normal := p.Sub(q)
				if dist > 1e-6 {
					normal = normal.Scale(1 / dist)
				} else {

					normal = tri.Normal()
					if normal.Dot(p.Sub(tri.A)) < 0 {
						normal = normal.Neg()
					}

				}
				best_depth = depth
				best = Contact{Point: q, Normal: normal, Depth: depth, TriangleIndex: idx}

			}
			if best_depth > 0 {
				*out = append(*out, best)
			}

		}
		return

	}
	if node.left >= 0 {
		m.capsuleNode(node.left, query, c, out)
	}
	if node.right >= 0 {
		m.capsuleNode(node.right, query, c, out)
	}

}

// MoveCapsule moves a capsule and resolves penetrations against the mesh. It is
// intentionally conservative for the platformer: small substeps plus iterative
// depenetration. Velocity response is handled by the player controller.
func (m *Mesh) MoveCapsule(c Capsule, delta maths.Vec3) (Capsule, bool) {

	length := delta.Length()
	if length > maths.Epsilon {

		step_size := c.Radius * 0.5
		if step_size < 0.02 {
			step_size = 0.02
		}
		steps := int(math.Ceil(float64(length / step_size)))
		if steps < 1 {
			steps = 1
		}
		if steps > 64 {
			steps = 64
		}
		step := delta.Scale(1 / float32(steps))
		collided := false
		for i := 0; i < steps; i++ {

			c = c.Translated(step)
			var is_hit bool
			c, is_hit = m.ResolveCapsule(c)
			collided = collided || is_hit

		}
		return c, collided

	} else {
		return c, false
	}

}

// ResolveCapsule pushes a capsule out of static geometry without moving it
// deliberately. It is used after dynamic actor-vs-actor separation to keep
// characters from being pushed through walls.
func (m *Mesh) ResolveCapsule(c Capsule) (Capsule, bool) {

	collided := false
	if m == nil {
		return c, false
	}
	for iter := 0; iter < 4; iter++ {

		contacts := m.CapsuleContacts(c)
		if len(contacts) == 0 {
			break
		}
		collided = true
		var push maths.Vec3
		for _, contact := range contacts {
			push = push.Add(contact.Normal.Scale(contact.Depth))
		}
		if push.LengthSquared() <= maths.Epsilon {
			break
		}
		c = c.Translated(push)

	}
	return c, collided

}
