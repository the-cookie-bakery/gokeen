// Package netplay implements LAN hosting, discovery, lobby/control messages,
// and UDP input/snapshot transport for the authoritative session simulation.
package netplay

import "gokeen/game/session"

const (
	ProtocolVersion = 12
	DiscoveryPort   = 27114
	DefaultPort     = 27115
	MaxPlayersLimit = 8
)

var (
	inputMagic    = [4]byte{'G', 'K', 'I', '1'}
	snapshotMagic = [4]byte{'G', 'K', 'S', '1'}
)

var eventTypeCodes = map[session.EventType]uint8{
	session.EventShot:              1,
	session.EventHit:               2,
	session.EventKill:              3,
	session.EventSpawn:             4,
	session.EventRespawn:           5,
	session.EventReloadStart:       6,
	session.EventReloadDone:        7,
	session.EventEmpty:             8,
	session.EventChargeStart:       9,
	session.EventChargeEnd:         10,
	session.EventMatchWon:          11,
	session.EventChargeDash:        12,
	session.EventChargeImpact:      13,
	session.EventYorpVoice:         14,
	session.EventGargVoice:         15,
	session.EventYorpAttack:        16,
	session.EventGargBite:          17,
	session.EventCheckpoint:        18,
	session.EventTeleport:          19,
	session.EventLevelExit:         20,
	session.EventPickup:            21,
	session.EventDoorOpen:          22,
	session.EventSwitch:            23,
	session.EventHazard:            24,
	session.EventShotBeam:          25,
	session.EventObjectiveComplete: 26,
	session.EventScript:            27,
	session.EventVorticonSlash:     28,
	session.EventVorticonSpit:      29,
	session.EventBurn:              30,
	session.EventPlasma:            31,
	session.EventPlasmaImpact:      32,
}

var codeEventTypes = func() map[uint8]session.EventType {

	out := make(map[uint8]session.EventType, len(eventTypeCodes))
	for t, c := range eventTypeCodes {
		out[c] = t
	}
	return out

}()
