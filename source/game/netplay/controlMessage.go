package netplay

// TCP control messages are newline-delimited JSON.
type controlMessage struct {
	Type      string      `json:"type"`
	Version   int         `json:"version,omitempty"`
	Name      string      `json:"name,omitempty"`
	Message   string      `json:"message,omitempty"`
	Slot      int         `json:"slot,omitempty"`
	Token     uint32      `json:"token,omitempty"`
	Lobby     *LobbyState `json:"lobby,omitempty"`
	LevelJSON string      `json:"level_json,omitempty"`
}
