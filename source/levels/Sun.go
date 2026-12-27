package levels

type Sun struct {
	Direction Vec3     `json:"direction"`
	Color     RGBColor `json:"color"`
	Intensity float32  `json:"intensity"`
}
