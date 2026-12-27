package blenderasset

type LegRole struct {
	Hip  string  `json:"hip"`
	Knee string  `json:"knee"`
	End  string  `json:"end"`
	Foot string  `json:"foot,omitempty"`
	Side float32 `json:"side"`
}
