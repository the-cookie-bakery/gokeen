package assets

type SourceAsset struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Style    string `json:"style"`
	Category string `json:"category"`
	Group    string `json:"group"`
	Path     string `json:"path"`
	MeshID   string `json:"mesh_id,omitempty"`
}
