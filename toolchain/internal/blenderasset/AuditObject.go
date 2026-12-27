package blenderasset

type AuditObject struct {
	Name          string     `json:"name"`
	Type          string     `json:"type"`
	Parent        string     `json:"parent"`
	Location      [3]float64 `json:"location"`
	Rotation      [3]float64 `json:"rotation"`
	Scale         [3]float64 `json:"scale"`
	Modifiers     []string   `json:"modifiers,omitempty"`
	Constraints   int        `json:"constraints,omitempty"`
	HasShapeKeys  bool       `json:"has_shape_keys,omitempty"`
	MaterialSlots []string   `json:"material_slots,omitempty"`
	VertexGroups  []string   `json:"vertex_groups,omitempty"`
	UVLayers      []string   `json:"uv_layers,omitempty"`
	Collections   []string   `json:"collections,omitempty"`
}
