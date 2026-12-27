package netplay

type DiscoveryBeacon struct {
	Protocol   int           `json:"protocol"`
	ServerName string        `json:"server_name"`
	HostName   string        `json:"host_name"`
	Port       int           `json:"port"`
	MaxPlayers int           `json:"max_players"`
	Humans     int           `json:"humans"`
	Started    bool          `json:"started"`
	Settings   LobbySettings `json:"settings"`
}
