package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "math"
import "sort"

// PogoContactTime is the spring compression window before automatic takeoff.
const PogoContactTime = .075

// Evading excludes combat hits only. Hazards and falls remain active.
func (a *Actor) Evading() bool {

	p := profiles[a.Kind]
	return a.Alive && a.Dodge.Remaining > 0 && a.Dodge.Remaining > p.DodgeDuration-p.DodgeProtection+.00001

}

func (a *Actor) DodgePhase() float32 {

	if a.Dodge.Remaining > 0 && profiles[a.Kind].DodgeDuration > 0 {
		return 1 - a.Dodge.Remaining/profiles[a.Kind].DodgeDuration
	} else {
		return 0
	}

}

// The server and prediction must consume button edges in the same order.
func (a *Actor) movementInput(cmd Command, dt float32) maths.Vec3 {

	forward := AimDirection(cmd.Yaw, 0)
	right := forward.Cross(maths.V3(0, 1, 0))
	wish := forward.Scale(cmd.Forward).Add(right.Scale(cmd.Strafe))
	if wish.LengthSquared() > 1 {
		wish = wish.Normalize()
	}
	a.Dodge.update(cmd, wish, profiles[a.Kind], a.Grounded && a.SpecialActive == false, dt)
	a.updateSpecial(cmd, dt)
	return wish

}

func (a *Actor) momentumClamp() {

	limit := a.Profile().MaxMomentum
	if limit <= 0 {
		return
	}
	if a.Momentum.LengthSquared() > limit*limit {
		a.Momentum = a.Momentum.Normalize().Scale(limit)
	}

}

// Update before movement and weapons, even in mid-air. Only contact with
// a support can change jump velocity; switching equipment never does.
func (a *Actor) updateSpecial(cmd Command, dt float32) {

	if a.Kind != KindKeen || a.PogoEnabled == false {
		a.SpecialActive = false
	} else if cmd.Special && a.SpecialHeld == false && a.Dodge.Remaining <= 0 {
		a.SpecialActive = a.SpecialActive == false
	}
	a.SpecialHeld = cmd.Special
	pressed := cmd.Jump && a.JumpHeld == false
	a.JumpHeld = cmd.Jump
	if a.SpecialActive == false {

		a.BounceTime, a.BoostBuffer = 0, 0
		a.Boosted = false
		return

	}
	a.BoostBuffer = max(0, a.BoostBuffer-dt)
	if pressed == true {
		a.BoostBuffer = .09
	}
	if a.Grounded == true {
		a.BounceTime += dt
	} else {
		a.BounceTime = 0
	}

}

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
	Dodge           DodgeState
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
	PogoEnabled   bool // Ownership lasts until the level changes.
	SpecialActive bool
	SpecialHeld   bool
	JumpHeld      bool
	BounceTime    float32
	BoostBuffer   float32
	Boosted       bool
	HasGun        bool
	Keys          uint8
	PickupScore   int

	// Shared transient combat state.
	AttackCooldown  float32
	burstLeft       int
	leapCooldown    float32
	burnSource      ActorID
	burnTicks       int
	burnTimer       float32
	SpawnProtection float32
	HitFlash        float32
	RespawnTimer    float32
	Effect          ActorEffect
	freezeButtons   uint8
	thawImmunity    float32
	LastAttacker    ActorID
	VoiceCooldown   float32
	AlertTimer      float32
	noticed         ActorID
	// Focus stores target.ID + 1 (player IDs start at zero). Zero means
	// no focus. Replicated so clients can aim alien gaze consistently.
	Focus ActorID

	// Robot vision and engagement state.
	RobotState     RobotState
	RobotAimTimer  float32
	RobotLostTimer float32
	RobotLastSeen  maths.Vec3

	// Garg charge state.
	Charge      ChargeState
	ChargeTimer float32
	ChargeDir   maths.Vec3
	ChargeHit   bool

	// Neutral Vorticon Elder state. Debts are per Keen attacker and count only
	// landed weapon hits; Focus is the currently pursued debtor while Owed > 0.
	ElderDebts         []ElderDebt
	ElderCastTimer     float32
	ElderCastCooldown  float32
	ElderConjureTimer  float32
	ElderPatrolTimer   float32
	ElderPatrolYaw     float32
	ElderHome          maths.Vec3
	ElderGoal          maths.Vec3
	ElderHasGoal       bool
	ElderJumpYaw       float32
	ElderJumpTimer     float32
	ElderJumpTarget    maths.Vec3
	ElderHasJumpTarget bool
	ElderAimTarget     maths.Vec3
	ElderAimTimer      float32
	ElderReleaseTimer  float32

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

	if a.Kind != KindKeen {
		return a.Center()
	} else {
		return a.Eye()
	}

}

func (a *Actor) Direction() maths.Vec3 {
	return AimDirection(a.Yaw, 0)
}

const AlertDuration = .6

// notice is edge-triggered. A neutral Elder can notice Keen without acquiring
// combat focus or creating a debt.
func (a *Actor) notice(target *Actor) {

	if target == nil {

		a.noticed = 0
		return

	} else if a.noticed == target.ID+1 {
		return
	}
	a.noticed = target.ID + 1
	a.AlertTimer = AlertDuration
	if a.Kind != KindVorticonElder && target.Kind == KindKeen && target.AlertTimer <= 0 {
		target.AlertTimer = AlertDuration
	}

}

// CanSee uses the same eye ray for acquisition, firing and the rendered laser.
// Martians detect in all directions. The neutral Elder notices Keen without
// having to put the two on opposing teams.
func (a *Actor) CanSee(target *Actor, space physics.Space) bool {

	if target == nil || target.Alive == false {
		return false
	} else if a.Kind == KindVorticonElder {
		if target.Kind != KindKeen {
			return false
		}
	} else if target.Team.Enemy(a.Team) == false {
		return false
	}
	eye := a.Eye()
	delta := target.FocusPoint().Sub(eye)
	distance := delta.Length()
	if distance > RobotVisionRange {
		return false
	} else if a.Kind != KindGarg && a.Kind != KindYorp {

		flat := maths.V3(delta.X, 0, delta.Z)
		length := flat.Length()
		if length > 1e-4 && flat.Dot(a.Direction()) < length*float32(math.Cos(float64(RobotFovHalfAngle))) {
			return false
		}

	}
	if space == nil || distance <= .2 {
		return true
	} else {

		_, blocked := space.Raycast(maths.NewRay(eye, delta.Scale(1/distance)), distance-.2)
		return blocked == false

	}

}

func (a *Actor) elderDebt(target ActorID) int {

	if a == nil {
		return 0
	}
	key := elderDebtKey(target)
	for _, debt := range a.ElderDebts {
		if debt.Target == key {
			return debt.Owed
		}
	}
	return 0

}

func (a *Actor) addElderDebt(target ActorID, count int) {

	if a == nil || count <= 0 {
		return
	}
	key := elderDebtKey(target)
	for index := range a.ElderDebts {
		if a.ElderDebts[index].Target == key {

			a.ElderDebts[index].Owed += count
			return

		}
	}
	a.ElderDebts = append(a.ElderDebts, ElderDebt{Target: key, Owed: count})

}

func (a *Actor) settleElderDebt(target ActorID) {

	if a == nil {
		return
	}
	key := elderDebtKey(target)
	for index := range a.ElderDebts {
		if a.ElderDebts[index].Target == key {

			a.ElderDebts[index].Owed--
			if a.ElderDebts[index].Owed <= 0 {
				a.ElderDebts = append(a.ElderDebts[:index], a.ElderDebts[index+1:]...)
			}
			break

		}
	}
	if a.Focus != 0 && a.elderDebt(elderDebtTarget(a.Focus)) <= 0 {

		a.Focus = 0
		for _, debt := range a.ElderDebts {
			if debt.Owed > 0 {

				a.Focus = debt.Target
				break

			}
		}

	}

}

func (a *Actor) clearElderDebts() {

	if a == nil {
		return
	}
	a.ElderDebts = nil
	a.Focus = 0
	a.ElderCastTimer = 0

}

func (a *Actor) settleInvalidFocus() {

	if a == nil {
		return
	}
	if a.Focus != 0 && a.elderDebt(elderDebtTarget(a.Focus)) <= 0 {
		a.Focus = 0
	}
	for _, debt := range a.ElderDebts {
		if debt.Owed > 0 {

			a.Focus = debt.Target
			return

		}
	}
	a.ElderDebts = nil
	a.Focus = 0
	a.ElderCastTimer = 0

}

// ApplyElderDamage returns the literal hit count consumed by one qualifying
// hit and records the attacker debt. It is called by applyDamage only for
// Elder targets and Keen attackers.
func (a *Actor) ApplyElderDamage(attacker ActorID) int {

	if (a != nil && a.Alive == true) && a.Health > 0 {

		a.Health--
		if a.Health < 0 {
			a.Health = 0
		}
		a.addElderDebt(attacker, 1)
		// The latest attacker becomes the focus; older debts remain recorded.
		a.Focus = elderDebtKey(attacker)
		a.ElderCastTimer = 0
		return 1

	} else {
		return 0
	}

}

// ElderDebtsFor returns a sorted copy for tests and diagnostics.
func (a *Actor) ElderDebtsFor() []ElderDebt {

	if a == nil {
		return nil
	}
	out := append([]ElderDebt(nil), a.ElderDebts...)
	for index := range out {
		out[index].Target = elderDebtTarget(out[index].Target)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Target < out[j].Target })
	return out

}
