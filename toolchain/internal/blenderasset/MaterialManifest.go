package blenderasset

type MaterialManifest struct {
	ID          string          `json:"id,omitempty"`
	Name        string          `json:"name,omitempty"`
	Albedo      string          `json:"albedo"`
	Surface     string          `json:"surface,omitempty"`
	AlbedoUVSet uint8           `json:"albedo_uv_set,omitempty"`
	AlbedoBlend string          `json:"albedo_blend,omitempty"`
	AlbedoFlags uint32          `json:"albedo_flags,omitempty"`
	ExtraLayers []LayerManifest `json:"extra_layers,omitempty"`
	BaseColor   [4]float32      `json:"base_color,omitempty"`
	Specular    [3]float32      `json:"specular,omitempty"`
	Shininess   float32         `json:"shininess,omitempty"`
	Emissive    [3]float32      `json:"emissive,omitempty"`
	AlphaMode   string          `json:"alpha_mode,omitempty"`
	AlphaCutoff float32         `json:"alpha_cutoff,omitempty"`
	DoubleSided bool            `json:"double_sided,omitempty"`
}
