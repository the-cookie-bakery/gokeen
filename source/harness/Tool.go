package harness

import "encoding/json"

// Tool describes one callable operation. InputSchema is a JSON Schema object
// understood by a model or other client. Write tools all accept
// {"operations":[...],"expected_revision":N}.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Write       bool            `json:"write,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}
