package session

import (
	"math"
	"sort"

	maths "gokeen/engine/mathematics"
)

const (
	ElderMaxHits          = 10
	ElderCastTelegraph    = 0.55
	ElderCastCooldown     = 1.15
	ElderCastRange        = 14
	ElderWaveSpeed        = 10
	ElderWaveRadius       = 0.28
	ElderWaveLifetime     = 3.2
	ElderWaveDamage       = 10
	ElderConjureInterval  = 14
	ElderConjureFirstTime = 7
	ElderPatrolSpeed      = 0.20
)

// ElderDebt records how many landed hits the Elder owes one Keen attacker.
type ElderDebt struct {
	Target ActorID
	Owed   int
}

// ElderConjurer is implemented by a host-side bridge that submits an ordinary
// harness spawn_item transaction. Returning true means the transaction landed
// and the effective level now contains the pickup.
type ElderConjurer interface {
	ConjureElderItem(owner ActorID, item string, position maths.Vec3) bool
}

// ElderWaveView is the public snapshot view of one retaliatory projectile.
type ElderWaveView struct {
	Owner     ActorID
	Target    ActorID
	Position  maths.Vec3
	Direction maths.Vec3
	Life      float32
}

type elderWave struct {
	owner  ActorID
	target ActorID
	pos    maths.Vec3
	dir    maths.Vec3
	life   float32
}

type elderConjureRequest struct {
	owner ActorID
	item  string
}

var elderConjureItems = []string{"pizza", "battery", "soda", "chocolate", "teddy"}

// ActorID zero is the "no actor" sentinel elsewhere, while the first spawned
// actor legitimately has ID zero. Elder debt entries therefore store a key
// shifted by one; the public helpers always take and return real ActorIDs.
func elderDebtKey(target ActorID) ActorID { return target + 1 }
func elderDebtTarget(key ActorID) ActorID { return key - 1 }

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

// SetElderConjurer installs the host bridge used for autonomous conjuring.
// Passing nil disables conjuring while leaving all other Elder behavior intact.
func (s *Session) SetElderConjurer(conjurer ElderConjurer) {
	if s != nil {
		s.elderConjurer = conjurer
	}
}

// ElderWaves returns snapshot views of active retaliatory projectiles.
func (s *Session) ElderWaves() []ElderWaveView {
	if s == nil {
		return nil
	}
	out := make([]ElderWaveView, 0, len(s.elderWaves))
	for _, wave := range s.elderWaves {
		out = append(out, ElderWaveView{Owner: wave.owner, Target: wave.target, Position: wave.pos, Direction: wave.dir, Life: wave.life})
	}
	return out
}

func (s *Session) elderByDebt(focus ActorID) *Actor {
	for _, actor := range s.actorList() {
		if actor != nil && actor.Alive && actor.Kind == KindVorticonElder && actor.elderDebt(focus) > 0 {
			return actor
		}
	}
	return nil
}

// elderCommand handles neutral patrol, autonomous conjuring, and retaliation
// against the current debtor. It never calls nearestEnemy and never attacks a
// friendly or unrelated actor.
func (s *Session) elderCommand(a *Actor, dt float32) Command {
	if a == nil || a.Alive == false {
		return Command{}
	}
	a.ElderCastCooldown -= dt
	if a.ElderReleaseTimer > 0 {
		a.ElderReleaseTimer -= dt
		debtorActive := a.Focus != 0 && a.elderDebt(elderDebtTarget(a.Focus)) > 0
		if debtorActive == false {
			return Command{Yaw: a.Yaw}
		}
	}
	if a.ElderAimTimer > 0 {
		a.ElderAimTimer -= dt
		debtorActive := a.Focus != 0 && a.elderDebt(elderDebtTarget(a.Focus)) > 0
		if debtorActive == false {
			dx, dz := a.ElderAimTarget.X-a.Position.X, a.ElderAimTarget.Z-a.Position.Z
			if dx*dx+dz*dz > 1e-6 {
				a.Yaw = float32(math.Atan2(float64(dx), float64(-dz)))
			}
			// Stand still and hold the kinetic-aim pose toward the pending
			// creation while the shimmer preview fades in.
			return Command{Yaw: a.Yaw}
		}
	}
	if a.ElderCastTimer > 0 {
		a.ElderCastTimer -= dt
		target := s.actorByID(elderDebtTarget(a.Focus))
		if target == nil || target.Alive == false || a.elderDebt(elderDebtTarget(a.Focus)) <= 0 {
			a.ElderCastTimer = 0
		} else if a.ElderCastTimer <= 0 {
			a.ElderCastTimer = 0
			s.spawnElderWave(a, target)
			a.ElderReleaseTimer = .4
			a.ElderCastCooldown = ElderCastCooldown
		}
		return Command{Yaw: a.Yaw}
	}
	target := s.actorByID(elderDebtTarget(a.Focus))
	if a.Focus != 0 && (target == nil || target.Alive == false || a.elderDebt(target.ID) <= 0) {
		// Drop invalid debt and choose the next debtor if one exists.
		a.settleInvalidFocus()
		target = s.actorByID(elderDebtTarget(a.Focus))
	}
	if target != nil {
		delta := target.Position.Sub(a.Position)
		dx, dz := delta.X, delta.Z
		distance := float32(math.Sqrt(float64(dx*dx + dz*dz)))
		targetYaw := float32(math.Atan2(float64(dx), float64(-dz)))
		origin := a.Eye()
		clear := distance <= ElderCastRange && s.hasClearShot(origin, target.Center(), distance)
		if clear {
			a.Yaw = targetYaw
			if a.ElderCastCooldown <= 0 {
				// Telegraph first; the visible EventElderCast is emitted when
				// spawnElderWave actually launches the projectile.
				a.ElderCastTimer = ElderCastTelegraph
			}
			return Command{Yaw: targetYaw}
		}
		desired := s.botNavDirection(a, target, dt)
		if desired.LengthSquared() == 0 {
			desired = delta.Normalize()
		}
		cmd := botMoveCommand(targetYaw, desired)
		if a.Grounded && a.leapCooldown <= 0 && (target.Position.Y-a.Position.Y > 0.55 || distance > 2.2) {
			cmd.Jump = true
			a.leapCooldown = 1.25
		}
		return cmd
	}

	// Neutral: move slowly around home and periodically request an item. The
	// request is queued and flushed after the simulation step so the host can
	// install the harness transaction safely.
	a.ElderConjureTimer -= dt
	if a.ElderConjureTimer <= 0 {
		a.ElderConjureTimer = ElderConjureInterval
		if s.elderConjurer != nil {
			item := elderConjureItems[int((uint64(s.tick)+uint64(a.ID)*7)%uint64(len(elderConjureItems)))]
			s.pendingElderConjures = append(s.pendingElderConjures, elderConjureRequest{owner: a.ID, item: item})
		}
	}
	if a.ElderHasGoal {
		return s.elderExpansionCommand(a)
	}
	a.ElderPatrolTimer -= dt
	if a.ElderPatrolTimer <= 0 {
		a.ElderPatrolTimer = 2.4
		toHome := a.ElderHome.Sub(a.Position)
		desired := float32((uint64(s.tick)+uint64(a.ID)*13)%360) * maths.DegToRad
		if toHome.LengthSquared() > 36 {
			desired = float32(math.Atan2(float64(toHome.X), float64(-toHome.Z)))
		}
		if yaw, ok := s.clearElderPatrolYaw(a, desired); ok {
			a.ElderPatrolYaw = yaw
		} else {
			a.ElderPatrolTimer = 0.4
		}
	} else if s.elderPatrolClear(a, a.ElderPatrolYaw) == false {
		// A moving obstacle or a newly exposed edge invalidates the corridor
		// before the timer expires. Look for any safe heading immediately.
		if yaw, ok := s.clearElderPatrolYaw(a, a.ElderPatrolYaw+maths.Pi); ok {
			a.ElderPatrolYaw = yaw
		}
	}
	if a.Grounded && s.elderPatrolClear(a, a.ElderPatrolYaw) {
		// Patrol speed is intentionally slow. The probe checks ground support
		// ahead of the capsule and two body heights for walls, so the Elder
		// turns around instead of walking off a tile edge.
		a.Yaw = a.ElderPatrolYaw
		return Command{Yaw: a.Yaw, Forward: ElderPatrolSpeed}
	}
	return Command{Yaw: a.ElderPatrolYaw}
}

// elderPatrolClear reports whether a short step in yaw direction keeps ground
// under the capsule and remains clear of world geometry at knee and chest
// height. It is deterministic and uses only the filtered world collision space.
func (s *Session) elderPatrolClear(a *Actor, yaw float32) bool {
	if a == nil {
		return false
	}
	if s.World == nil {
		return true
	}
	dir := AimDirection(yaw, 0)
	for _, distance := range []float32{0.55, 0.95} {
		ahead := a.Position.Add(dir.Scale(distance))
		ground_start := ahead.Add(maths.V3(0, 0.45, 0))
		ground, ok := s.World.Raycast(maths.NewRay(ground_start, maths.V3(0, -1, 0)), 1.1)
		if ok == false || absf(ground.Point.Y-a.Position.Y) > 0.35 {
			return false
		}
		for _, height := range []float32{0.45, 1.25} {
			from := a.Position.Add(maths.V3(0, height, 0))
			if _, blocked := s.World.Raycast(maths.NewRay(from, dir), distance-0.05); blocked {
				return false
			}
		}
	}
	return true
}

// clearElderPatrolYaw tries a preferred heading, then deterministic turns at
// 45-degree increments, returning the first corridor that stays on ground.
func (s *Session) clearElderPatrolYaw(a *Actor, preferred float32) (float32, bool) {
	if s.elderPatrolClear(a, preferred) {
		return preferred, true
	}
	offsets := []float32{0.25 * maths.Pi, -0.25 * maths.Pi, 0.5 * maths.Pi, -0.5 * maths.Pi, 0.75 * maths.Pi, -0.75 * maths.Pi, maths.Pi, 0.125 * maths.Pi, -0.125 * maths.Pi, 0.375 * maths.Pi, -0.375 * maths.Pi, 0.625 * maths.Pi, -0.625 * maths.Pi, 0.875 * maths.Pi, -0.875 * maths.Pi}
	for _, offset := range offsets {
		candidate := float32(math.Mod(float64(preferred+offset+maths.Pi*4), math.Pi*2) - float64(maths.Pi))
		if s.elderPatrolClear(a, candidate) {
			return candidate, true
		}
	}
	return preferred, false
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

func (s *Session) actorByID(id ActorID) *Actor {
	for _, actor := range s.actorList() {
		if actor.ID == id {
			return actor
		}
	}
	return nil
}

func (s *Session) spawnElderWave(owner, target *Actor) {
	if owner == nil || target == nil || owner.Alive == false || target.Alive == false {
		return
	}
	if owner.elderDebt(target.ID) <= 0 {
		return
	}
	origin := owner.Eye()
	delta := target.Center().Sub(origin)
	if delta.LengthSquared() < 1e-6 {
		return
	}
	dir := delta.Normalize()
	s.elderWaves = append(s.elderWaves, elderWave{
		owner: owner.ID, target: target.ID,
		pos: origin.Add(dir.Scale(0.55)), dir: dir, life: ElderWaveLifetime,
	})
	s.events = append(s.events, Event{Tick: s.tick, Type: EventElderCast, Actor: owner.ID, Target: target.ID, Team: TeamNone, Origin: origin, Point: origin.Add(dir.Scale(0.55)), Direction: dir})
}

// stepElderWaves advances already-launched retaliatory waves. They collide with
// world geometry and only damage the focused debtor. Dodging or spawn
// protection lets a wave pass through without settling debt.
func (s *Session) stepElderWaves(dt float32) {
	if len(s.elderWaves) == 0 {
		return
	}
	kept := s.elderWaves[:0]
	for _, wave := range s.elderWaves {
		owner := s.actorByID(wave.owner)
		target := s.actorByID(wave.target)
		if owner == nil || owner.Alive == false || owner.Kind != KindVorticonElder || owner.elderDebt(wave.target) <= 0 || target == nil || target.Alive == false {
			continue
		}
		wave.life -= dt
		if wave.life <= 0 {
			continue
		}
		step := wave.dir.Scale(ElderWaveSpeed * dt)
		length := step.Length()
		next := wave.pos.Add(step)
		if length > 0 && s.hasClearShot(wave.pos, next, length) == false {
			s.events = append(s.events, Event{Tick: s.tick, Type: EventElderWaveImpact, Actor: wave.owner, Target: wave.target, Team: TeamNone, Point: wave.pos, Direction: wave.dir})
			continue
		}
		wave.pos = next
		center := target.Center()
		radius := profiles[target.Kind].Radius + ElderWaveRadius
		if wave.pos.Sub(center).LengthSquared() <= radius*radius {
			if target.Evading() == false && target.SpawnProtection <= 0 {
				actual := s.applyDamage(target, owner, ElderWaveDamage, false, wave.pos, wave.dir)
				if actual > 0 {
					owner.settleElderDebt(target.ID)
					s.events = append(s.events, Event{Tick: s.tick, Type: EventElderWaveHit, Actor: wave.owner, Target: target.ID, Team: TeamNone, Amount: actual, Point: wave.pos, Direction: wave.dir})
					continue
				}
			}
			// Evaded or temporarily protected: the wave keeps travelling.
		}
		kept = append(kept, wave)
	}
	s.elderWaves = kept
}

// flushElderConjures runs after the simulation scheduler, so installing a
// harness transaction cannot invalidate collections being iterated this tick.
func (s *Session) flushElderConjures() {
	if len(s.pendingElderConjures) == 0 {
		return
	}
	requests := s.pendingElderConjures
	s.pendingElderConjures = nil
	if s.elderConjurer == nil {
		return
	}
	offsets := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}}
	for _, request := range requests {
		owner := s.actorByID(request.owner)
		if owner == nil || owner.Alive == false {
			continue
		}
		placed := false
		baseX := math.Round(float64(owner.Position.X))
		baseY := math.Round(float64(owner.Position.Y))
		baseZ := math.Round(float64(owner.Position.Z))
		for _, offset := range offsets {
			// The world harness works on the 1 m grid; snap the Elder's
			// continuous movement position before proposing an adjacent cell.
			position := maths.V3(float32(baseX)+float32(offset[0]), float32(baseY), float32(baseZ)+float32(offset[1]))
			if s.elderConjurer.ConjureElderItem(owner.ID, request.item, position) {
				s.events = append(s.events, Event{Tick: s.tick, Type: EventElderConjure, Actor: owner.ID, Name: request.item, Team: TeamNone, Point: position})
				placed = true
				break
			}
		}
		_ = placed
	}
}

// ApplyElderDamage returns the literal hit count consumed by one qualifying
// hit and records the attacker debt. It is called by applyDamage only for
// Elder targets and Keen attackers.
func (a *Actor) ApplyElderDamage(attacker ActorID) int {
	if a == nil || a.Alive == false || a.Health <= 0 {
		return 0
	}
	a.Health--
	if a.Health < 0 {
		a.Health = 0
	}
	a.addElderDebt(attacker, 1)
	// The latest attacker becomes the focus; older debts remain recorded.
	a.Focus = elderDebtKey(attacker)
	a.ElderCastTimer = 0
	return 1
}

func (s *Session) cancelElderConjures(owner ActorID) {
	if len(s.pendingElderConjures) == 0 {
		return
	}
	kept := s.pendingElderConjures[:0]
	for _, request := range s.pendingElderConjures {
		if request.owner != owner {
			kept = append(kept, request)
		}
	}
	s.pendingElderConjures = kept
	// Persist already-installed waves? Pending waves target this Elder's debt
	// and are removed by the debtor check in stepElderWaves. No overlay rollback
	// occurs here: completed conjures intentionally survive the Elder's death.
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

// SetElderGoal asks one neutral Elder to walk or jump toward a newly created
// expansion target. Combat debts take priority and leave the goal pending.
func (s *Session) SetElderGoal(id ActorID, target maths.Vec3) bool {
	actor := s.actorByID(id)
	if actor == nil || actor.Alive == false || actor.Kind != KindVorticonElder {
		return false
	}
	actor.ElderGoal = target
	actor.ElderHasGoal = true
	actor.ElderJumpTimer = 0
	return true
}

// ClearElderGoal cancels an expansion target.
func (s *Session) ClearElderGoal(id ActorID) bool {
	actor := s.actorByID(id)
	if actor == nil || actor.Kind != KindVorticonElder {
		return false
	}
	actor.ElderHasGoal = false
	actor.ElderJumpTimer = 0
	return true
}

func (s *Session) elderExpansionCommand(a *Actor) Command {
	goal := a.ElderGoal
	dx, dz := goal.X-a.Position.X, goal.Z-a.Position.Z
	horizontal := float32(math.Sqrt(float64(dx*dx + dz*dz)))
	dy := goal.Y - a.Position.Y
	if horizontal < 0.42 && absf(dy) < 0.65 {
		a.ElderHasGoal = false
		a.ElderJumpTimer = 0
		a.ElderHasJumpTarget = false
		return Command{Yaw: a.Yaw}
	}
	if horizontal < 0.05 {
		return Command{Yaw: a.Yaw}
	}
	yaw := float32(math.Atan2(float64(dx), float64(-dz)))
	if a.Grounded == false {
		// Closed-loop air control steers to the exact jump landing target (the
		// next stair tread or isolated platform), not merely the final goal.
		target := goal
		if a.ElderHasJumpTarget {
			target = a.ElderJumpTarget
		}
		toTarget := target.Sub(a.Position)
		remaining := float32(math.Sqrt(float64(toTarget.X*toTarget.X + toTarget.Z*toTarget.Z)))
		airYaw := a.Yaw
		if remaining > 0.02 {
			airYaw = float32(math.Atan2(float64(toTarget.X), float64(-toTarget.Z)))
		}
		speed := float32(0.9)
		if remaining < 0.35 {
			speed = -0.9
		} else if remaining < 0.75 {
			speed = 0.15
		}
		return Command{Yaw: airYaw, Forward: speed}
	}
	a.ElderHasJumpTarget = false
	if s.elderPatrolClear(a, yaw) {
		speed := float32(0.38)
		if horizontal < 1.2 {
			speed = 0.28
		}
		if a.ElderJumpTimer > 0 {
			a.ElderJumpTimer = 0
		}
		return Command{Yaw: yaw, Forward: speed}
	}
	offsets := []float32{0, 0.2, -0.2, 0.4, -0.4, 0.65, -0.65}
	for _, offset := range offsets {
		candidate := yaw + offset
		if forward, landing, ok := s.elderJumpReach(a, candidate); ok {
			a.ElderJumpYaw = candidate
			a.ElderJumpTimer = 0.15
			a.ElderJumpTarget = landing
			a.ElderHasJumpTarget = true
			return Command{Yaw: candidate, Forward: forward, Jump: true}
		}
	}
	return Command{Yaw: yaw}
}

// elderJumpReach probes whether a jump in yaw lands on another supported
// surface within non-pogo jump height. It returns the recommended initial
// forward input and the exact landing target used for mid-air steering.
func (s *Session) elderJumpReach(a *Actor, yaw float32) (float32, maths.Vec3, bool) {
	if s.World == nil {
		return 0, maths.Vec3{}, false
	}
	dir := AimDirection(yaw, 0)
	for _, distance := range []float32{1.0, 1.25, 1.5, 2.0, 2.5, 3.0} {
		landing := a.Position.Add(dir.Scale(distance))
		ray := maths.NewRay(landing.Add(maths.V3(0, 2.2, 0)), maths.V3(0, -1, 0))
		hit, ok := s.World.Raycast(ray, 3.5)
		if ok == false {
			continue
		}
		rise := hit.Point.Y - a.Position.Y
		if rise < -0.3 || rise > 1.15 {
			continue
		}
		if rise > 0.35 && distance > 2.15 {
			// The first stair tread may be two cells away to clear the capsule;
			// later treads are adjacent.
			continue
		}
		clearHeight := float32(0.75)
		if rise > 0.35 {
			clearHeight = rise + 0.65
		}
		blocked := false
		for _, height := range []float32{clearHeight, clearHeight + 0.7} {
			from := a.Position.Add(maths.V3(0, height, 0))
			if _, hitBlocked := s.World.Raycast(maths.NewRay(from, dir), distance-0.2); hitBlocked {
				blocked = true
				break
			}
		}
		if blocked {
			continue
		}
		forward := float32(0.42)
		if rise > 0.35 {
			forward = 0.34
			if distance > 1.1 {
				forward = 0.52
			}
			if distance > 1.8 {
				forward = 0.68
			}
		} else if distance > 2.7 {
			forward = 0.58
		} else if distance > 2.2 {
			forward = 0.50
		}
		target := maths.V3(landing.X, hit.Point.Y, landing.Z)
		return forward, target, true
	}
	return 0, maths.Vec3{}, false
}

// SetElderAim makes a neutral Elder stand still and aim at target for duration
// seconds while a harness creation shimmer is pending.
func (s *Session) SetElderAim(id ActorID, target maths.Vec3, duration float32) bool {
	actor := s.actorByID(id)
	if actor == nil || actor.Alive == false || actor.Kind != KindVorticonElder || duration <= 0 {
		return false
	}
	actor.ElderAimTarget = target
	actor.ElderAimTimer = duration
	return true
}

// StartElderRelease briefly plays the attack/magic-release state after an
// Elder creation commits, replacing the removed dedicated conjure clip.
func (s *Session) StartElderRelease(id ActorID, duration float32) bool {
	actor := s.actorByID(id)
	if actor == nil || actor.Alive == false || actor.Kind != KindVorticonElder || duration <= 0 {
		return false
	}
	if duration > actor.ElderReleaseTimer {
		actor.ElderReleaseTimer = duration
	}
	return true
}
