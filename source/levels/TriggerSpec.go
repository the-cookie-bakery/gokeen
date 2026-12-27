package levels

import "encoding/json"

type TriggerSpec struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Transform  TransformSpec   `json:"transform"`
	Size       *Vec3           `json:"size,omitempty"`
	Radius     float32         `json:"radius,omitempty"`
	Properties json.RawMessage `json:"properties,omitempty"`
	Editor     *EditorMeta     `json:"editor,omitempty"`
}
