package netplay

type HostOptions struct {
	ServerName  string
	HostName    string
	Port        int
	MaxPlayers  int
	YorpCount   int
	GargCount   int
	ScoreLimit  int
	TeamMode    string
	AutoBalance bool
}

func (o *HostOptions) normalize() {

	if o.ServerName == "" {
		o.ServerName = o.HostName + "'s Arena"
	}
	if o.HostName == "" {
		o.HostName = "Host"
	}
	if o.Port <= 0 || o.Port > 65535 {
		o.Port = DefaultPort
	}
	if o.MaxPlayers < 1 {
		o.MaxPlayers = 4
	}
	if o.MaxPlayers > MaxPlayersLimit {
		o.MaxPlayers = MaxPlayersLimit
	}
	if o.YorpCount < 0 {
		o.YorpCount = 0
	}
	if o.GargCount < 0 {
		o.GargCount = 0
	}
	if o.ScoreLimit < 0 {
		o.ScoreLimit = 0
	}
	if o.TeamMode != "pvp" {
		o.TeamMode = "coop"
	}

}
