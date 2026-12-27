package netplay

import "gokeen/game/session"
import "time"

type timedSnapshot struct {
	snap session.Snapshot
	at   time.Time
}
