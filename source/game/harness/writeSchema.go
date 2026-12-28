package gameharness

import "encoding/json"

func writeSchema(kind string) json.RawMessage {

	value, _ := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"expected_revision": map[string]any{"type": "integer", "minimum": 0},
			"operations": map[string]any{
				"type": "array", "minItems": 1,
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{"type": "string"}, "kind": map[string]any{"const": kind},
						"target": map[string]any{"type": "string"}, "payload": map[string]any{"type": "object"},
					},
					"required": []string{"id", "kind"},
				},
			},
		},
		"required": []string{"expected_revision", "operations"},
	})
	return value

}
