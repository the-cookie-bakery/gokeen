package levels

type LightSpec struct {
	ID        string        `json:"id"`
	Type      LightType     `json:"type"`
	Transform TransformSpec `json:"transform"`
	Color     RGBColor      `json:"color"`
	Intensity float32       `json:"intensity"`
	Range     float32       `json:"range,omitempty"`
	InnerCone float32       `json:"inner_cone_degrees,omitempty"`
	OuterCone float32       `json:"outer_cone_degrees,omitempty"`
	Editor    *EditorMeta   `json:"editor,omitempty"`
}
