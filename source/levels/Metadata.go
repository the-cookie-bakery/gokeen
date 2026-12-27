package levels

type Metadata struct {
	Author string            `json:"author,omitempty"`
	Notes  string            `json:"notes,omitempty"`
	Tags   []string          `json:"tags,omitempty"`
	Extras map[string]string `json:"extras,omitempty"`
}
