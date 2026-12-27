package session

func (t Team) EnemyTeam() Team {

	if t == TeamKeen {
		return TeamAlien
	} else if t == TeamAlien {
		return TeamKeen
	} else {
		return TeamNone
	}

}

type Team uint8

func (t Team) String() string {
	switch t {

	case TeamKeen:
		return "Keen"

	case TeamAlien:
		return "Alien"

	default:
		return "None"

	}
}

func (t Team) Enemy(other Team) bool {
	return t != TeamNone && other != TeamNone && t != other
}
