// Package session contains the headless authoritative simulation used by
// solo play, LAN hosts, and future clients. It owns actors for every human
// slot and bot, movement collision, weapons, damage, spawning, scoring, and
// deterministic bot decisions. It has no SDL, Vulkan, or network dependencies.
package session

import (
	"math"

	"gokeen/engine/mathematics"
)

type Team uint8

const (
	TeamNone Team = iota
	TeamKeen
	TeamAlien
)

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

type ActorKind uint8

const (
	KindKeen ActorKind = iota + 1
	KindYorp
	KindGarg
	KindVorticon
)

func (k ActorKind) String() string {
	switch k {
	case KindKeen:
		return "keen"
	case KindYorp:
		return "yorp"
	case KindGarg:
		return "garg"
	case KindVorticon:
		return "vorticon"
	default:
		return "unknown"
	}
}

type ActorID uint32

// PlayerConfig describes one human-controlled slot. Slots are zero-based and
// stable for the lifetime of a session. The simulation never assumes there
// are only one or two slots.
type PlayerConfig struct {
	Name string
	Team Team
}

// Config controls the initial composition of a session. ScoreLimit zero means
// an endless skirmish.
type Config struct {
	Players       []PlayerConfig
	YorpCount     int
	GargCount     int
	VorticonCount int
	ScoreLimit    int
	FriendlyFire  bool
	// EntrySpawn optionally names an entity in the level where the first human
	// slot enters (sublevel doors / returns). Empty uses the normal spawns.
	EntrySpawn string
}

// Transition describes a pending level change triggered by a door.
type Transition struct {
	Level  string
	Spawn  string
	Return string
	Done   bool
}

// Command is one actor's input for a simulation tick. Humans provide it from
// input devices (or later from the network); bots fill the same structure from
// their AI. Yaw uses the engine convention: forward = (sin(yaw), 0, -cos(yaw)).
type Command struct {
	Forward float32
	Strafe  float32
	Yaw     float32
	Pitch   float32
	Jump    bool
	Fire    bool
	Reload  bool
	// Climb is vertical pole movement (-1 down .. 1 up) while overlapping a
	// climbable pole tile.
	Climb float32
}

type Profile struct {
	Kind         ActorKind
	Radius       float32
	Height       float32
	EyeHeight    float32
	MoveSpeed    float32
	Acceleration float32
	AirControl   float32
	JumpSpeed    float32
	Gravity      float32
	// AirDrag is the exponential decay rate of inherited momentum in air.
	// GroundFriction is the linear deceleration of inherited momentum on ground.
	AirDrag        float32
	GroundFriction float32
	MaxMomentum    float32
	Mass           float32
	MaxHealth      int
	HeadHeight     float32
	HeadRadius     float32
	RespawnTime    float32
	// ModelScale, ModelOffsetY, and ModelOffsetZ are presentation hints for
	// runtimes that render the legacy meshes. They are deliberately kept out of
	// collision and weapon logic.
	ModelScale   float32
	ModelOffsetY float32
	ModelOffsetZ float32
}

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

func ProfileFor(kind ActorKind) (Profile, bool) {
	p, ok := profiles[kind]
	return p, ok
}

type WeaponSpec struct {
	Name           string
	Damage         int
	HeadMultiplier float32
	FireInterval   float32
	Magazine       int
	ReloadTime     float32
	Range          float32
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

type ChargeState uint8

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

// Actor is one simulated character. Position is the feet position.
type Actor struct {
	ID       ActorID
	Kind     ActorKind
	Team     Team
	Owner    int // human slot, or -1 for a bot
	Name     string
	Position maths.Vec3
	Velocity maths.Vec3
	// Momentum is inherited world velocity (moving platforms, launches). It
	// decays through air drag and ground friction instead of being erased by
	// normal movement control.
	Momentum maths.Vec3
	// SupportVelocity is the velocity of the moving platform supporting the
	// actor this tick. Jumping or walking off converts it into Momentum.
	SupportVelocity maths.Vec3
	Yaw             float32
	Pitch           float32
	Grounded        bool
	Alive           bool
	Health          int
	MaxHealth       int

	// Human weapon state.
	Weapon       WeaponSpec
	Ammo         int
	Magazine     int
	Reloading    bool
	ReloadTimer  float32
	FireCooldown float32

	// Keen pickup / key state.
	PogoEnabled bool
	HasGun      bool
	Keys        uint8
	PickupScore int

	// Shared transient combat state.
	AttackCooldown  float32
	SpawnProtection float32
	HitFlash        float32
	RespawnTimer    float32
	LastAttacker    ActorID
	VoiceCooldown   float32
	// Focus is the actor this bot is currently targeting/attacking. Zero means
	// no focus. Replicated so clients can aim alien gaze consistently.
	Focus ActorID

	// Garg charge state.
	Charge      ChargeState
	ChargeTimer float32
	ChargeDir   maths.Vec3
	ChargeHit   bool

	// Bot navigation state.
	path         []int
	pathNode     int
	pathTarget   maths.Vec3
	repathTimer  float32
	stuckTimer   float32
	lastProgress maths.Vec3
	lastTarget   ActorID
}

func (a *Actor) Profile() Profile {
	p, _ := ProfileFor(a.Kind)
	return p
}

// Eye returns the world-space eye position used for the first-person camera,
// hitscan origin, and line-of-sight checks.
func (a *Actor) Eye() maths.Vec3 {
	p := a.Profile()
	return a.Position.Add(maths.V3(0, p.EyeHeight, 0))
}

// Center returns a point roughly in the middle of the actor's body.
func (a *Actor) Center() maths.Vec3 {
	p := a.Profile()
	return a.Position.Add(maths.V3(0, p.Height*0.5, 0))
}

// FocusPoint returns the point an alien should look at when focusing on this
// actor. For human Keen targets that is the eye/camera position so the alien
// visibly looks the player in the eye.
func (a *Actor) FocusPoint() maths.Vec3 {
	if a.Kind == KindKeen {
		return a.Eye()
	}
	return a.Center()
}

func (a *Actor) Direction() maths.Vec3 {
	return AimDirection(a.Yaw, 0)
}

// AimDirection converts yaw/pitch to a unit forward vector.
func AimDirection(yaw, pitch float32) maths.Vec3 {
	cp := float32(math.Cos(float64(pitch)))
	sp := float32(math.Sin(float64(pitch)))
	sy := float32(math.Sin(float64(yaw)))
	cy := float32(math.Cos(float64(yaw)))
	v := maths.V3(sy*cp, sp, -cy*cp)
	if v.LengthSquared() < 1e-12 {
		return maths.V3(0, 0, -1)
	}
	return v.Normalize()
}

// YawFromDirection returns yaw for a horizontal direction.
func YawFromDirection(d maths.Vec3) float32 {
	return float32(math.Atan2(float64(d.X), float64(-d.Z)))
}

type EventType string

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

// KeyMask returns the key bit for a color name, or zero for unknown colors.
func KeyMask(color string) uint8 {
	switch color {
	case "blue":
		return KeyBlue
	case "yellow":
		return KeyYellow
	case "red":
		return KeyRed
	case "green":
		return KeyGreen
	default:
		return 0
	}
}

// Event describes something that happened during a tick. Clients use these for
// feedback (tracers, hit markers, kill feed) and future networking.
type Event struct {
	Tick      uint64
	Type      EventType
	Name      string
	Actor     ActorID
	Target    ActorID
	Slot      int
	Team      Team
	Amount    int
	Headshot  bool
	Score     int
	Origin    maths.Vec3
	Direction maths.Vec3
	Point     maths.Vec3
	Normal    maths.Vec3
}

// Snapshot is a plain copy of the session state. It is not yet the wire
// format, but it gives rendering and tests a stable read-only view.
type ScriptVariableView struct {
	Entity string
	Name   string
	Value  float32
}

type ScriptTagView struct {
	Entity string
	Tag    string
}

type ScriptTimerView struct {
	Entity    string
	ID        string
	Event     string
	Remaining float32
	Repeat    float32
	ArgsJSON  []byte
}

type SpawnedEntityView struct {
	SourceID   string
	Prefab     string
	Transform  maths.Transform
	Properties []byte
}

type Snapshot struct {
	Tick       uint64
	Time       float32
	Score      [3]int
	Winner     Team
	Actors     []Actor
	Elevators  []ElevatorView
	Objectives []string
	Variables  []ScriptVariableView
	Tags       []ScriptTagView
	Timers     []ScriptTimerView
	Spawned    []SpawnedEntityView
	// Events is populated only by network snapshot encoding; local Snapshot()
	// callers receive events directly from Step instead.
	Events []Event
}
