package arena

import "gokeen/game/netplay"
import "gokeen/game/session"
import "gokeen/levels"

// sessionConfigForLevel chooses initial bot counts for a level. Only the
// built-in arena uses external bot settings; authored levels spawn aliens from
// their explicit spawn markers, with none when no markers exist.
func sessionConfigForLevel(level *levels.Level, players []session.PlayerConfig, host_net *netplay.Host, entry_spawn string, fallback_yorps, fallback_gargs, fallback_vorticons int) session.Config {

	cfg := session.Config{
		Players:    players,
		EntrySpawn: entry_spawn,
	}
	if level != nil && level.ID == "arena" {

		if host_net != nil {

			settings := host_net.Lobby().Settings
			cfg.YorpCount = settings.YorpCount
			cfg.GargCount = settings.GargCount
			cfg.VorticonCount = 0
			cfg.ScoreLimit = settings.ScoreLimit

		} else {

			cfg.YorpCount = fallback_yorps
			cfg.GargCount = fallback_gargs
			cfg.VorticonCount = fallback_vorticons

		}
		return cfg

	}
	if level != nil {

		for _, entity := range level.Entities {

			switch entity.Type {

			case "yorp_spawn":
				cfg.YorpCount++

			case "garg_spawn":
				cfg.GargCount++

			case "vorticon_spawn":
				cfg.VorticonCount++

			}

		}

	}
	return cfg

}
