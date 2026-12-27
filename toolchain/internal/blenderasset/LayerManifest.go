package blenderasset

type LayerManifest struct {
	Image string `json:"image"`
	UVSet uint8  `json:"uv_set,omitempty"`
	Blend string `json:"blend,omitempty"`
	Flags uint32 `json:"flags,omitempty"`
}
