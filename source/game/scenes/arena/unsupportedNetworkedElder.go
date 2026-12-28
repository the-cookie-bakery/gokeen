package arena

import "gokeen/levels"

// unsupportedNetworkedElder reports whether a level requests the neutral
// Elder before its debts, wave projectiles, and harness overlay are replicated
// by the LAN snapshot protocol.
func unsupportedNetworkedElder(level *levels.Level) bool {

	if level != nil {

		for _, entity := range level.Entities {
			if entity.Type == "vorticon_elder_spawn" {
				return true
			}
		}
		return false

	} else {
		return false
	}

}
