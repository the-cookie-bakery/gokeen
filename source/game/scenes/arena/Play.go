package arena

import "gokeen/game/session"
import "gokeen/levels"

// Play runs a solo arena/campaign level session chain.
func Play(host Host, id levels.LevelID) (next string, quit bool, err error) {
	return PlaySession(host, id, []session.PlayerConfig{{Name: "Player", Team: session.TeamKeen}}, nil)
}
