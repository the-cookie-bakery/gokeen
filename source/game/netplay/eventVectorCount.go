package netplay

import "gokeen/game/session"

func eventVectorCount(t session.EventType) int {
	switch t {

	case session.EventShot, session.EventShotBeam:
		return 12

	case session.EventYorpAttack:
		return 9

	case session.EventChargeStart, session.EventChargeDash, session.EventChargeImpact, session.EventGargBite, session.EventTeleport:
		return 6

	case session.EventPickup, session.EventDoorOpen, session.EventSwitch, session.EventHazard:
		return 3

	default:
		return 0

	}
}
