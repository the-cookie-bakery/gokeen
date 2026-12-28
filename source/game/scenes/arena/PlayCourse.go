package arena

import "gokeen/game/session"
import "gokeen/levels"

// PlayCourse yields to the campaign results screen after one course.
func PlayCourse(host Host, id levels.LevelID) (bool, error) {

	level, _, err := host.Library().Load(id)
	if err == nil {

		_, quit, play_err := playLevel(host, level, []session.PlayerConfig{{Name: "Player", Team: session.TeamKeen}}, nil, "")
		host.TakePendingSpawn()
		return quit, play_err

	} else {
		return false, err
	}

}
