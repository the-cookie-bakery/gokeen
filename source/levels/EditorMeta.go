package levels

type EditorMeta struct {
	Layer  string            `json:"layer,omitempty"`
	Group  string            `json:"group,omitempty"`
	Locked bool              `json:"locked,omitempty"`
	Hidden bool              `json:"hidden,omitempty"`
	Extras map[string]string `json:"extras,omitempty"`
}
