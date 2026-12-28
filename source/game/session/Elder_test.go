package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/levels"
import "encoding/json"
import "math"
import "testing"

func elderTestSession(t *testing.T, elderX float32) (*Session, *Actor, *Actor) {

	t.Helper()
	level := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "elder_test", Name: "Elder Test",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 0, 0}},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: json.RawMessage(`{"slot":1}`)},
			{ID: "elder", Type: "vorticon_elder_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{elderX, 0, 0}}},
		},
	}
	sim, err := NewFromLevel(level, flatWorld(), Config{Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	human := sim.ActorByOwner(0)
	human.SpawnProtection = 0
	var elder *Actor
	for _, actor := range sim.Actors() {
		if actor.Kind == KindVorticonElder {

			elder = actor
			elder.SpawnProtection = 0

		}
	}
	if elder == nil {
		t.Fatal("authored elder marker did not spawn a neutral Elder")
	}
	return sim, human, elder

}

func runFor(sim *Session, seconds float32) []Event {

	dt := float32(1.0 / 120.0)
	var events []Event
	for elapsed := float32(0); elapsed < seconds; elapsed += dt {
		events = append(events, sim.Step(dt)...)
	}
	return events

}

func TestElder_NeutralDoesNotAttackOrEnterHostileSpawner(t *testing.T) {

	sim, _, elder := elderTestSession(t, 3)
	if elder.Team != TeamNone || elder.Kind.IsVorticon() || elder.Focus != 0 {
		t.Fatalf("elder = team %v vorticon=%v focus=%d", elder.Team, elder.Kind.IsVorticon(), elder.Focus)
	}
	events := runFor(sim, 2.0)
	for _, event := range events {
		if event.Type == EventElderCast || event.Type == EventElderWaveHit || event.Type == EventHit {
			t.Fatalf("neutral elder produced hostile event: %+v", event)
		}
	}
	if elder.Alive == false || len(sim.ElderWaves()) != 0 {
		t.Fatal("neutral elder died or fired without a debt")
	}

}

func TestElder_LiteralTenHitsAndNoEnvironmentalDeath(t *testing.T) {

	sim, human, elder := elderTestSession(t, 3)
	delta := elder.Center().Sub(human.Center()).Normalize()
	if got := sim.applyDamage(elder, nil, 10, false, elder.Center(), delta); got != 0 {
		t.Fatalf("environmental damage consumed %d hits", got)
	}
	for hit := 1; hit <= 9; hit++ {

		actual := sim.applyDamage(elder, human, 999, true, elder.Center(), delta)
		if actual != 1 || elder.Health != ElderMaxHits-hit || elder.Alive == false {
			t.Fatalf("hit %d: actual=%d health=%d alive=%v", hit, actual, elder.Health, elder.Alive)
		}

	}
	if debt := elder.elderDebt(human.ID); debt != 9 {
		t.Fatalf("debt after nine hits = %d", debt)
	}
	sim.applyDamage(elder, human, 999, false, elder.Center(), delta)
	if elder.Alive || elder.Health != 0 {
		t.Fatalf("elder survived tenth hit: alive=%v health=%d", elder.Alive, elder.Health)
	}
	runFor(sim, 2.0)
	if elder.Alive == true {
		t.Fatal("elder respawned after death")
	}
	if len(elder.ElderDebts) != 0 || elder.Focus != 0 {
		t.Fatal("death left active debts")
	}

}

func TestElder_RetaliatesExactlyAsManyTimesAsHit(t *testing.T) {

	sim, human, elder := elderTestSession(t, 3.5)
	delta := elder.Center().Sub(human.Center()).Normalize()
	sim.applyDamage(elder, human, 34, false, elder.Center(), delta)
	sim.applyDamage(elder, human, 34, false, elder.Center(), delta)
	if debt := elder.elderDebt(human.ID); debt != 2 {
		t.Fatalf("debt = %d", debt)
	}
	events := runFor(sim, 6.0)
	hits := 0
	casts := 0
	for _, event := range events {
		switch event.Type {

		case EventElderWaveHit:
			hits++

		case EventElderCast:
			casts++

		}
	}
	if hits != 2 {
		t.Fatalf("wave hits = %d, want exactly 2; casts = %d", hits, casts)
	}
	if human.Health != 100-2*ElderWaveDamage {
		t.Fatalf("keen health = %d", human.Health)
	}
	if elder.elderDebt(human.ID) != 0 || elder.Focus != 0 {
		t.Fatalf("debt/focus not cleared: %v focus=%d", elder.ElderDebts, elder.Focus)
	}
	if len(sim.ElderWaves()) != 0 {
		t.Fatal("wave remained after debt settled")
	}
	// Staying friendly after the debt is paid: no further attacks.
	more := runFor(sim, 2.0)
	for _, event := range more {
		if event.Type == EventElderWaveHit {
			t.Fatal("elder continued attacking after settling the exact debt")
		}
	}

}

func TestElder_DodgedWaveDoesNotSettleDebt(t *testing.T) {

	sim, human, elder := elderTestSession(t, 3.5)
	delta := elder.Center().Sub(human.Center()).Normalize()
	sim.applyDamage(elder, human, 10, false, elder.Center(), delta)
	human.Dodge.Remaining = profiles[KindKeen].DodgeDuration
	sim.spawnElderWave(elder, human)
	if len(sim.ElderWaves()) != 1 {
		t.Fatal("wave did not spawn")
	}
	for i := 0; i < 60; i++ {
		sim.stepElderWaves(1.0 / 120.0)
	}
	if human.Health != 100 || elder.elderDebt(human.ID) != 1 {
		t.Fatalf("dodged wave changed health=%d debt=%d", human.Health, elder.elderDebt(human.ID))
	}

}

type fakeConjurer struct {
	calls    int
	items    []string
	position []maths.Vec3
}

func (f *fakeConjurer) ConjureElderItem(_ ActorID, item string, position maths.Vec3) bool {

	f.calls++
	f.items = append(f.items, item)
	f.position = append(f.position, position)
	return true

}

func TestElder_AutonomousConjuringUsesConjurerAndSurvivesDeath(t *testing.T) {

	sim, human, elder := elderTestSession(t, 3)
	conjurer := &fakeConjurer{}
	sim.SetElderConjurer(conjurer)
	events := runFor(sim, 12.0)
	conjured := 0
	for _, event := range events {
		if event.Type == EventElderConjure {
			conjured++
		}
	}
	if conjurer.calls == 0 || conjured == 0 {
		t.Fatalf("autonomous conjuring did not occur: calls=%d events=%d", conjurer.calls, conjured)
	}
	if conjurer.items[0] != "pizza" && conjurer.items[0] != "battery" && conjurer.items[0] != "soda" && conjurer.items[0] != "chocolate" && conjurer.items[0] != "teddy" {
		t.Fatalf("unexpected conjured item %q", conjurer.items[0])
	}
	// Death cancels queued requests but does not tell the host to roll back
	// already installed objects; the host owns that persistence.
	delta := elder.Center().Sub(human.Center()).Normalize()
	for i := 0; i < ElderMaxHits; i++ {
		sim.applyDamage(elder, human, 1, false, elder.Center(), delta)
	}
	if elder.Alive == true {
		t.Fatal("elder survived ten hits")
	}
	callsBefore := conjurer.calls
	runFor(sim, 7.0)
	if conjurer.calls != callsBefore {
		t.Fatal("dead elder continued conjuring")
	}

}

func TestElder_TracksMultipleAttackersAndReleasesEachIndependently(t *testing.T) {

	sim, first, elder := elderTestSession(t, 3.5)
	second := sim.spawnActor(KindKeen, TeamKeen, 1, "Second", maths.V3(3.5, 0, 1.5), false)
	second.SpawnProtection = 0
	delta := elder.Center().Sub(first.Center()).Normalize()
	sim.applyDamage(elder, first, 10, false, elder.Center(), delta)
	sim.applyDamage(elder, second, 10, false, elder.Center(), delta)
	sim.applyDamage(elder, first, 10, false, elder.Center(), delta)
	if elder.elderDebt(first.ID) != 2 || elder.elderDebt(second.ID) != 1 {
		t.Fatalf("debts first=%d second=%d", elder.elderDebt(first.ID), elder.elderDebt(second.ID))
	}
	if elder.elderDebt(elderDebtTarget(elder.Focus)) != 2 {
		t.Fatal("latest attacker did not become focus")
	}
	// First debt settles to zero, then the focus transfers to the second Keen.
	// This uses the same settlement helper called by a landed wave.
	owner := elder
	owner.settleElderDebt(first.ID)
	owner.settleElderDebt(first.ID)
	if owner.elderDebt(first.ID) != 0 || owner.elderDebt(second.ID) != 1 {
		t.Fatalf("after first settles: first=%d second=%d", owner.elderDebt(first.ID), owner.elderDebt(second.ID))
	}
	if owner.elderDebt(elderDebtTarget(owner.Focus)) != 1 {
		t.Fatal("focus did not transfer to the remaining debtor")
	}
	owner.settleElderDebt(second.ID)
	if owner.Focus != 0 || len(owner.ElderDebts) != 0 {
		t.Fatalf("all debts should be clear: %+v focus=%d", owner.ElderDebts, owner.Focus)
	}

}

func TestElder_RealWeaponFireCountsOneHitPerShot(t *testing.T) {

	sim, human, elder := elderTestSession(t, 3)
	human.Yaw = float32(math.Pi / 2)
	delta := elder.Center().Sub(human.Eye())
	yaw := float32(math.Atan2(float64(delta.X), float64(-delta.Z)))
	pitch := float32(math.Asin(float64(delta.Y / delta.Length())))
	sim.SetCommand(0, Command{Yaw: yaw, Pitch: pitch, Fire: true})
	hits := 0
	for tick := 0; tick < 3; tick++ {
		for _, event := range sim.Step(1.0 / 120.0) {
			if event.Type == EventHit && event.Target == elder.ID && event.Actor == human.ID {

				hits += 1
				if event.Amount != 1 {
					t.Fatalf("weapon hit reported amount %d, want literal 1", event.Amount)
				}

			}
		}
	}
	if hits == 0 {
		t.Fatal("real Keen weapon fire did not hit the Elder")
	}
	if elder.Health != ElderMaxHits-hits || elder.elderDebt(human.ID) != hits {
		t.Fatalf("health=%d hits=%d debt=%d", elder.Health, hits, elder.elderDebt(human.ID))
	}

}

func boundedElderWorld() *physics.Mesh {

	const minX, maxX, minZ, maxZ = float32(-2), float32(2), float32(-1), float32(1)
	a, b, c, d := maths.V3(minX, 0, minZ), maths.V3(maxX, 0, minZ), maths.V3(maxX, 0, maxZ), maths.V3(minX, 0, maxZ)
	return physics.NewMesh([]physics.Triangle{{A: a, B: c, C: b}, {A: a, B: d, C: c}})

}

func TestElder_PatrolStopsAtEdgesAndTurns(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "elder_patrol", Name: "Elder Patrol",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 0, 0}},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: json.RawMessage(`{"slot":1}`)},
			{ID: "elder", Type: "vorticon_elder_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{1.5, 0, 0}, Rotation: levels.Euler{0, 0, 0}}},
		},
	}
	sim, err := NewFromLevel(level, boundedElderWorld(), Config{Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	var elder *Actor
	for _, actor := range sim.Actors() {
		if actor.Kind == KindVorticonElder {
			elder = actor
		}
	}
	if elder == nil {
		t.Fatal("missing elder")
	}
	start := elder.Position
	maxX, maxZ := float32(-100), float32(-100)
	for tick := 0; tick < 120*20; tick++ {

		sim.Step(1.0 / 120.0)
		if elder.Position.Y < -0.5 {
			t.Fatalf("elder fell off the platform at tick %d: %v", tick, elder.Position)
		}
		if elder.Position.X > maxX {
			maxX = elder.Position.X
		}
		if elder.Position.Z > maxZ {
			maxZ = elder.Position.Z
		}

	}
	if elder.Position.Y < -0.2 {
		t.Fatalf("elder ended below the platform: %v", elder.Position)
	}
	if maxX > 2.05 || maxZ > 1.05 {
		t.Fatalf("elder crossed the platform edge: maxX=%.3f maxZ=%.3f pos=%v", maxX, maxZ, elder.Position)
	}
	if elder.Position.Distance(start) < 0.2 {
		t.Fatalf("elder never patrolled: start=%v end=%v", start, elder.Position)
	}

}

func walledElderWorld() *physics.Mesh {

	const s = float32(30)
	floor := []physics.Triangle{
		{A: maths.V3(-s, 0, -s), B: maths.V3(s, 0, s), C: maths.V3(s, 0, -s)},
		{A: maths.V3(-s, 0, -s), B: maths.V3(-s, 0, s), C: maths.V3(s, 0, s)},
	}
	ax, bx := float32(1.8), float32(2.0)
	ay, by := float32(0), float32(4)
	az, bz := float32(-20), float32(20)
	wall := []physics.Triangle{
		{A: maths.V3(ax, ay, az), B: maths.V3(bx, by, bz), C: maths.V3(bx, ay, bz)},
		{A: maths.V3(ax, ay, az), B: maths.V3(ax, by, az), C: maths.V3(bx, by, bz)},
		{A: maths.V3(ax, ay, az), B: maths.V3(bx, ay, bz), C: maths.V3(bx, by, bz)},
		{A: maths.V3(ax, ay, az), B: maths.V3(bx, by, bz), C: maths.V3(ax, by, az)},
	}
	return physics.NewMesh(append(floor, wall...))

}

func TestElder_BlockedWaveDoesNotSettleDebt(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "elder_blocked", Name: "Elder Blocked",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 0, 0}},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: json.RawMessage(`{"slot":1}`)},
			{ID: "elder", Type: "vorticon_elder_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{4, 0, 0}}},
		},
	}
	sim, err := NewFromLevel(level, walledElderWorld(), Config{Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	human := sim.ActorByOwner(0)
	human.SpawnProtection = 0
	var elder *Actor
	for _, actor := range sim.Actors() {
		if actor.Kind == KindVorticonElder {

			elder = actor
			elder.SpawnProtection = 0

		}
	}
	delta := elder.Center().Sub(human.Center()).Normalize()
	sim.applyDamage(elder, human, 10, false, elder.Center(), delta)
	events := runFor(sim, 2.5)
	hits := 0
	for _, event := range events {
		if event.Type == EventElderWaveHit {
			hits++
		}
	}
	if hits != 0 || human.Health != 100 || elder.elderDebt(human.ID) != 1 {
		t.Fatalf("blocked wave settled debt: hits=%d health=%d debt=%d", hits, human.Health, elder.elderDebt(human.ID))
	}

}

func twoPlatformWorld() *physics.Mesh {

	quad := func(minX, maxX, minZ, maxZ float32) []physics.Triangle {

		a, b, c, d := maths.V3(minX, 0, minZ), maths.V3(maxX, 0, minZ), maths.V3(maxX, 0, maxZ), maths.V3(minX, 0, maxZ)
		return []physics.Triangle{{A: a, B: c, C: b}, {A: a, B: d, C: c}}

	}
	tris := quad(-1, 3, -1, 2)
	tris = append(tris, quad(4, 8, -1, 2)...)
	return physics.NewMesh(tris)

}

func TestElder_ExpansionGoalJumpsGapAndClearsGoal(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "elder_jump_goal", Name: "Elder Jump Goal",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 0, 0}},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: json.RawMessage(`{"slot":1}`)},
			{ID: "elder", Type: "vorticon_elder_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{2, 0, 0.5}}},
		},
	}
	sim, err := NewFromLevel(level, twoPlatformWorld(), Config{Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	var elder *Actor
	for _, actor := range sim.Actors() {
		if actor.Kind == KindVorticonElder {
			elder = actor
		}
	}
	if elder == nil {
		t.Fatal("missing elder")
	}
	if sim.SetElderGoal(elder.ID, maths.V3(5, 0, 0.5)) == false {
		t.Fatal("SetElderGoal rejected live elder")
	}
	wasAirborne := false
	for tick := 0; tick < 120*6 && elder.ElderHasGoal; tick++ {

		sim.Step(1.0 / 120.0)
		if elder.Grounded == false && elder.Position.Y > 0.2 {
			wasAirborne = true
		}
		if elder.Position.Y < -0.5 {
			t.Fatalf("elder fell during jump at tick %d: %v", tick, elder.Position)
		}

	}
	if elder.ElderHasGoal == true {
		t.Fatalf("elder did not reach expansion goal: pos=%v", elder.Position)
	}
	if wasAirborne == false {
		t.Fatalf("elder reached the separated platform without jumping: pos=%v", elder.Position)
	}
	if elder.Position.X < 4 || elder.Position.Y < -0.2 {
		t.Fatalf("elder did not land on target platform: %v", elder.Position)
	}

}

func stairWorld() *physics.Mesh {

	quad := func(minX, maxX, y, minZ, maxZ float32) []physics.Triangle {

		a, b, c, d := maths.V3(minX, y, minZ), maths.V3(maxX, y, minZ), maths.V3(maxX, y, maxZ), maths.V3(minX, y, maxZ)
		return []physics.Triangle{{A: a, B: c, C: b}, {A: a, B: d, C: c}}

	}
	// First tread starts two cells from the starting corner so it clears the
	// Elder capsule; later treads overlap by one cell like a staircase.
	wall := func(x, top float32) []physics.Triangle {

		p0, p1, p2, p3 := maths.V3(x, 0, -1), maths.V3(x, top, -1), maths.V3(x, top, 2), maths.V3(x, 0, 2)
		return []physics.Triangle{
			{A: p0, B: p1, C: p2}, {A: p0, B: p2, C: p3},
			{A: p0, B: p2, C: p1}, {A: p0, B: p3, C: p2},
		}

	}
	tris := quad(-1, 1, 0, -1, 2)
	tris = append(tris, quad(2, 4, 1, -1, 2)...)
	tris = append(tris, quad(3, 5, 2, -1, 2)...)
	tris = append(tris, quad(4, 6, 3, -1, 2)...)
	tris = append(tris, wall(2, 1)...)
	tris = append(tris, wall(3, 2)...)
	tris = append(tris, wall(4, 3)...)
	return physics.NewMesh(tris)

}

func TestElder_ExpansionGoalClimbsStairSteps(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "elder_stairs", Name: "Elder Stairs",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 0, 0}},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: json.RawMessage(`{"slot":1}`)},
			{ID: "elder", Type: "vorticon_elder_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0.5}}},
		},
	}
	sim, err := NewFromLevel(level, stairWorld(), Config{Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	var elder *Actor
	for _, actor := range sim.Actors() {
		if actor.Kind == KindVorticonElder {
			elder = actor
		}
	}
	if elder == nil {
		t.Fatal("missing elder")
	}
	if sim.SetElderGoal(elder.ID, maths.V3(4.5, 3, 0.5)) == false {
		t.Fatal("SetElderGoal rejected")
	}
	for tick := 0; tick < 120*8 && elder.ElderHasGoal; tick++ {

		sim.Step(1.0 / 120.0)
		if elder.Position.Y < -0.5 {
			t.Fatalf("elder fell while climbing stairs at tick %d: %v", tick, elder.Position)
		}

	}
	if elder.ElderHasGoal == true {
		t.Fatalf("elder did not climb stairs: pos=%v", elder.Position)
	}
	if elder.Position.Y < 2.7 || elder.Position.X < 4.0 {
		t.Fatalf("elder did not reach upper stair landing: %v", elder.Position)
	}

}

func TestElder_AimStandsStillFacesTargetAndTimesOut(t *testing.T) {

	sim, _, elder := elderTestSession(t, 3)
	elder.ElderHasGoal = false
	target := maths.V3(3, 1, -6)
	if sim.SetElderAim(elder.ID, target, 2.0) == false {
		t.Fatal("SetElderAim rejected live Elder")
	}
	start := elder.Position
	for tick := 0; tick < 120; tick++ {
		sim.Step(1.0 / 120.0)
	}
	if elder.Position.Distance(start) > 0.05 {
		t.Fatalf("aiming Elder moved instead of standing still: start=%v end=%v", start, elder.Position)
	}
	wantYaw := float32(math.Atan2(float64(target.X-elder.Position.X), float64(-(target.Z - elder.Position.Z))))
	if math.Abs(float64(elder.Yaw-wantYaw)) > 0.05 {
		t.Fatalf("aim yaw=%v want=%v", elder.Yaw, wantYaw)
	}
	if elder.ElderAimTimer <= 0 {
		t.Fatal("aim ended before its duration")
	}
	runFor(sim, 1.2)
	if elder.ElderAimTimer > 0 {
		t.Fatal("aim timer did not expire")
	}
	// Creation release maps back to the attack state instead of a dedicated
	// conjure clip and likewise pauses the Elder briefly.
	if sim.StartElderRelease(elder.ID, 0.4) == false {
		t.Fatal("StartElderRelease rejected live Elder")
	}
	releaseStart := elder.Position
	runFor(sim, 0.2)
	if elder.ElderReleaseTimer <= 0 {
		t.Fatal("release timer expired too early")
	}
	if elder.Position.Distance(releaseStart) > 0.05 {
		t.Fatalf("Elder moved during magic release: start=%v end=%v", releaseStart, elder.Position)
	}
	runFor(sim, 0.3)
	if elder.ElderReleaseTimer > 0 {
		t.Fatal("release timer did not expire")
	}

}
