package components

// GeometryRef links an entity to authored level geometry.
type GeometryRef struct {
	Mesh      string
	Collision string
	Visible   bool
}
