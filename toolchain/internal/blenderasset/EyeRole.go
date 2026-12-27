package blenderasset

type EyeRole struct {
	Pivot  string     `json:"pivot"`
	Gaze   string     `json:"gaze"`
	Origin [3]float32 `json:"origin,omitempty"`
	Side   float32    `json:"side,omitempty"`
}
