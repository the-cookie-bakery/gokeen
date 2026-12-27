package blenderasset

type ArmRole struct {
	Upper string  `json:"upper"`
	Lower string  `json:"lower,omitempty"`
	Hand  string  `json:"hand,omitempty"`
	Side  float32 `json:"side"`
}
