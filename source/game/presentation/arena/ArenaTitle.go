package arena

import "gokeen/game/presentation/hud"
import "gokeen/game/session"
import "gokeen/levels"
import "fmt"

func ArenaTitle(level *levels.Level, sim *session.Session, human *session.Actor, hud hud.State) string {

	hp := 0
	ammo := 0
	state := ""
	if human != nil {

		hp = human.Health
		ammo = human.Magazine
		if human.Alive == false {
			state = fmt.Sprintf(" | DEAD %.1fs", human.RespawnTimer)
		} else if human.Reloading == true {
			state = " | RELOADING"
		}

	}
	extra := ""
	if hud.LastMessageTTL > 0 && hud.LastMessage != "" {
		extra = " | " + hud.LastMessage
	}
	return fmt.Sprintf("GoKeen Arena | HP %d | Ammo %d | Keen %d : %d Alien%s%s",
		hp, ammo, sim.Score(session.TeamKeen), sim.Score(session.TeamAlien), state, extra)

}
