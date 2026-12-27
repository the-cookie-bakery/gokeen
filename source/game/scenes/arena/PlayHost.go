package arena

import "gokeen/game/netplay"
import "gokeen/game/session"
import "gokeen/levels"

// PlayHost runs a LAN host arena session chain.
func PlayHost(host Host, id levels.LevelID, host_net *netplay.Host, players []session.PlayerConfig) (next string, quit bool, err error) {
	return PlaySession(host, id, players, host_net)
}
