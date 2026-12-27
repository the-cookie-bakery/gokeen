package netplay

type RosterPlayer struct {
	Slot      int    `json:"slot"`
	Name      string `json:"name"`
	Team      string `json:"team,omitempty"`
	IsHost    bool   `json:"is_host,omitempty"`
	Connected bool   `json:"connected"`
}
