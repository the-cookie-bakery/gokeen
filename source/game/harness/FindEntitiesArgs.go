package gameharness

// FindEntitiesArgs is the input to the discovery read tool.
type FindEntitiesArgs struct {
	Query    string      `json:"query,omitempty"`
	Kinds    []string    `json:"kinds,omitempty"`
	Category string      `json:"category,omitempty"`
	Near     *NearFilter `json:"near,omitempty"`
	Limit    int         `json:"limit,omitempty"`
}
