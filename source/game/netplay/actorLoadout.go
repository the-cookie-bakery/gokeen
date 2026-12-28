package netplay

import "gokeen/game/session"

type actorLoadout struct {
	Effect   session.ActorEffect
	Dodge    session.DodgeState
	Boosted  bool
	JumpHeld bool
	Ammo     int32
	Health   int16
}
