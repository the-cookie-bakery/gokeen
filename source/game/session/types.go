// Package session contains the headless authoritative simulation used by
// solo play, LAN hosts, and future clients. It owns actors for every human
// slot and bot, movement collision, weapons, damage, spawning, scoring, and
// deterministic bot decisions. It has no SDL, Vulkan, or network dependencies.
package session

const (
	TeamNone Team = iota
	TeamKeen
	TeamAlien
)

const (
	KindKeen ActorKind = iota + 1
	KindYorp
	KindGarg
	KindVorticon
)

var profiles = map[ActorKind]Profile{
	KindKeen: {
		Kind: KindKeen, Radius: 0.55, Height: 3.2, EyeHeight: 2.75,
		MoveSpeed: 8, Acceleration: 55, AirControl: 0.35, JumpSpeed: 9.5, Gravity: 26,
		AirDrag: 0.18, GroundFriction: 14, MaxMomentum: 26,
		Mass: 1, MaxHealth: 100, HeadHeight: 2.8, HeadRadius: 0.5, RespawnTime: 2.5,
		ModelScale: 0.036, ModelOffsetY: 0, ModelOffsetZ: 0,
	},
	KindYorp: {
		Kind: KindYorp, Radius: 0.45, Height: 1.8, EyeHeight: 1.3,
		MoveSpeed: 4.4, Acceleration: 32, AirControl: 0.25, JumpSpeed: 6.2, Gravity: 26,
		AirDrag: 0.18, GroundFriction: 14, MaxMomentum: 20,
		Mass: 0.6, MaxHealth: 40, HeadHeight: 1.45, HeadRadius: 0.42, RespawnTime: 2.0,
		ModelScale: 0.7, ModelOffsetY: 0.331, ModelOffsetZ: 0,
	},
	KindGarg: {
		Kind: KindGarg, Radius: 0.95, Height: 3.0, EyeHeight: 2.35,
		MoveSpeed: 3.8, Acceleration: 28, AirControl: 0.2, JumpSpeed: 0, Gravity: 26,
		AirDrag: 0.18, GroundFriction: 16, MaxMomentum: 24,
		Mass: 4, MaxHealth: 150, HeadHeight: 2.35, HeadRadius: 0.68, RespawnTime: 4.0,
		ModelScale: 1.0, ModelOffsetY: 0, ModelOffsetZ: 0,
	},
	KindVorticon: {
		Kind: KindVorticon, Radius: 0.50, Height: 2.5, EyeHeight: 2.0,
		MoveSpeed: 4.6, Acceleration: 34, AirControl: 0.2, JumpSpeed: 0, Gravity: 26,
		AirDrag: 0.18, GroundFriction: 15, MaxMomentum: 20,
		Mass: 1.2, MaxHealth: 55, HeadHeight: 2.0, HeadRadius: 0.38, RespawnTime: 3.0,
		ModelScale: 1.0, ModelOffsetY: 0, ModelOffsetZ: 0,
	},
}

var rifle = WeaponSpec{
	Name:           "Pulse Rifle",
	Damage:         34,
	HeadMultiplier: 2,
	FireInterval:   0.15,
	Magazine:       24,
	ReloadTime:     1.25,
	Range:          120,
}

const (
	ChargeNone ChargeState = iota
	ChargeWindup
	ChargeDashing
	ChargeRecover
)

const (
	YorpAttackRange  = 1.55
	YorpAttackDamage = 8
	YorpAttackDelay  = 0.85

	GargBiteRange     = 2.5
	GargBiteDamage    = 25
	GargBiteDelay     = 1.1
	GargChargeRange   = 18
	GargChargeMin     = 2.6
	GargChargeSpeed   = 16
	GargChargeWindup  = 0.55
	GargChargeTime    = 1.0
	GargChargeRecover = 0.85
	GargChargeDamage  = 55

	VorticonAttackRange  = 16
	VorticonPreferredMin = 7
	VorticonAttackDamage = 11
	VorticonAttackDelay  = 1.0
)

const (
	EventShot         EventType = "shot"
	EventHit          EventType = "hit"
	EventKill         EventType = "kill"
	EventSpawn        EventType = "spawn"
	EventRespawn      EventType = "respawn"
	EventReloadStart  EventType = "reload_start"
	EventReloadDone   EventType = "reload_done"
	EventEmpty        EventType = "empty"
	EventChargeStart  EventType = "charge_start"
	EventChargeDash   EventType = "charge_dash"
	EventChargeImpact EventType = "charge_impact"
	EventChargeEnd    EventType = "charge_end"
	EventYorpVoice    EventType = "yorp_voice"
	EventGargVoice    EventType = "garg_voice"
	EventYorpAttack   EventType = "yorp_attack"
	EventGargBite     EventType = "garg_bite"
	EventMatchWon     EventType = "match_won"
	EventCheckpoint   EventType = "checkpoint"
	EventTeleport     EventType = "teleport"
	EventLevelExit    EventType = "level_exit"
	EventPickup       EventType = "pickup"
	EventDoorOpen     EventType = "door_open"
	EventSwitch       EventType = "switch"
	EventHazard       EventType = "hazard"
	// EventShotBeam is a continuation beam segment after a shot crosses a
	// portal. It carries no muzzle flash or fire-audio semantics.
	EventShotBeam          EventType = "shot_beam"
	EventObjectiveComplete EventType = "objective_complete"
	EventScript            EventType = "script"
)

// Key bit masks stored in Actor.Keys.
const (
	KeyBlue uint8 = 1 << iota
	KeyYellow
	KeyRed
	KeyGreen
)
