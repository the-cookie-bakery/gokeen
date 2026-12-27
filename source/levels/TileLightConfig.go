package levels

// TileLight configures a light-source tile. Transparent lights emit a point
// light without rendering geometry; visible lights also render an emissive
// 1x1x1 lamp block using the arena lamp material for their type.
type TileLightConfig struct {
	Type      string   `json:"type"`
	Visible   bool     `json:"visible"`
	Color     RGBColor `json:"color"`
	Intensity float32  `json:"intensity"`
	Range     float32  `json:"range"`
}
