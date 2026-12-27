package blenderasset

type ClipManifest struct {
	Loop   bool   `json:"loop"`
	Action string `json:"action,omitempty"`
	ID     string `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
}
