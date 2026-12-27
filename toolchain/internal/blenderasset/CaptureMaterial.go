package blenderasset

type CaptureMaterial struct {
	Images        []string `json:"images,omitempty"`
	NodeTypes     []string `json:"node_types,omitempty"`
	HasPrincipled bool     `json:"has_principled"`
}
