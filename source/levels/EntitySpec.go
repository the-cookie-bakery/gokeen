package levels

import "encoding/json"

type EntitySpec struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Transform  TransformSpec   `json:"transform"`
	Properties json.RawMessage `json:"properties,omitempty"`
	Script     string          `json:"script,omitempty"`
	Editor     *EditorMeta     `json:"editor,omitempty"`
}
