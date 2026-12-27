package arena

import "gokeen/game/session"

func isEnemyActorKind(kind session.ActorKind) bool {
	return kind == session.KindYorp || kind == session.KindGarg || kind.IsVorticon() || kind == session.KindRobot
}
