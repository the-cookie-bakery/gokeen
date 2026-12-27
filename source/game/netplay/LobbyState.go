package netplay

type LobbyState struct {
	Protocol   int            `json:"protocol"`
	ServerName string         `json:"server_name"`
	HostName   string         `json:"host_name"`
	Port       int            `json:"port"`
	MaxPlayers int            `json:"max_players"`
	Level      string         `json:"level"`
	Players    []RosterPlayer `json:"players"`
	Settings   LobbySettings  `json:"settings"`
	Started    bool           `json:"started"`
}

func (l LobbyState) HumanCount() int {

	n := 0
	for _, p := range l.Players {
		if p.Connected == true {
			n++
		}
	}
	return n

}
