package assets

// StyleVariant pairs an authored mesh with its placement kind and palette group.
type StyleVariant struct {
	Mesh  MeshID `json:"mesh"`
	Kind  string `json:"kind"`
	Group string `json:"group"`
}
