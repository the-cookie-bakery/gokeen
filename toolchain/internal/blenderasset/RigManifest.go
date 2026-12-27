package blenderasset

type RigManifest struct {
	Body   string    `json:"body,omitempty"`
	Legs   []LegRole `json:"legs,omitempty"`
	Eyes   []EyeRole `json:"eyes,omitempty"`
	Arms   []ArmRole `json:"arms,omitempty"`
	Jaw    string    `json:"jaw,omitempty"`
	Head   string    `json:"head,omitempty"`
	Weapon string    `json:"weapon,omitempty"`
}
