package arena

import "gokeen/game/netplay"
import "gokeen/game/session"
import "gokeen/levels"
import "fmt"

// PlaySession runs a first-person session level and follows door transitions
// to subsequent levels until the player leaves or a campaign ends.
func PlaySession(host Host, id levels.LevelID, players []session.PlayerConfig, host_net *netplay.Host) (next string, quit bool, err error) {

	current := id
	entry_spawn := ""
	for {

		level, _, lerr := host.Library().Load(current)
		if lerr == nil {

			next, quit, err = playLevel(host, level, players, host_net, entry_spawn)
			if err != nil || quit {
				return next, quit, err
			} else if next == "" || next == MenuSentinel {
				return next, false, nil
			} else {

				entry_spawn = host.TakePendingSpawn()
				current = levels.LevelID(next)

			}

		} else {
			return "", false, fmt.Errorf("arena.PlaySession: Load level %q: %w", current, lerr)
		}

	}

}
