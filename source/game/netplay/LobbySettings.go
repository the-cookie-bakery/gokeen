package netplay

type LobbySettings struct {
	YorpCount   int    `json:"yorp_count"`
	GargCount   int    `json:"garg_count"`
	ScoreLimit  int    `json:"score_limit"`
	TeamMode    string `json:"team_mode,omitempty"`
	AutoBalance bool   `json:"auto_balance,omitempty"`
}
