package levels

type GeometryInstance struct {
	ID        string        `json:"id"`
	Mesh      string        `json:"mesh"`
	Collision string        `json:"collision,omitempty"`
	Transform TransformSpec `json:"transform"`
	Visible   *bool         `json:"visible,omitempty"`
}
