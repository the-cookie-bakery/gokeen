package levels

type Fog struct {
	Color RGBColor `json:"color"`
	Start float32  `json:"start"`
	End   float32  `json:"end"`
}
