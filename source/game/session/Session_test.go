package session

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/levels"
import "math"
import "testing"

func loadArenaWorld(t *testing.T) (*levels.Level, *physics.Mesh) {

	t.Helper()
	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	lvl, err := levels.LoadEmbedded("arena", levels.StoreResolver{Store: store}, nil)
	if err != nil {
		t.Fatal(err)
	}
	world, err := WorldFromLevel(store, lvl)
	if err != nil {
		t.Fatal(err)
	}
	return lvl, world

}

func flatWorld() *physics.Mesh {

	const s = float32(30)
	a, b, c, d := mathsV3(-s, 0, -s), mathsV3(s, 0, -s), mathsV3(s, 0, s), mathsV3(-s, 0, s)
	return physics.NewMesh([]physics.Triangle{{A: a, B: c, C: b}, {A: a, B: d, C: c}})

}

func TestArenaNavRoutes(t *testing.T) {

	lvl, world := loadArenaWorld(t)
	markers := map[ActorKind][]maths.Vec3{}
	for _, e := range lvl.Entities {
		switch e.Type {

		case "keen_spawn":
			markers[KindKeen] = append(markers[KindKeen], e.Transform.Position.Vector())

		case "yorp_spawn":
			markers[KindYorp] = append(markers[KindYorp], e.Transform.Position.Vector())

		case "garg_spawn":
			markers[KindGarg] = append(markers[KindGarg], e.Transform.Position.Vector())

		}
	}
	if len(markers[KindKeen]) == 0 || len(markers[KindYorp]) == 0 || len(markers[KindGarg]) == 0 {
		t.Fatal("arena is missing spawn markers")
	}
	for _, kind := range []ActorKind{KindYorp, KindGarg} {

		nav := buildNavGrid(world, profiles[kind])
		if nav == nil || len(nav.nodes) == 0 {
			t.Fatalf("%s: empty nav grid", kind)
		}
		for _, from := range markers[kind] {
			for _, to := range markers[KindKeen] {

				path := nav.path(from, to)
				if len(path) == 0 {
					t.Fatalf("%s: no path from %v to %v (%d nodes)", kind, from, to, len(nav.nodes))
				}

			}
		}

	}

}

func TestBotsTraverseArena(t *testing.T) {

	lvl, world := loadArenaWorld(t)
	s, err := NewFromLevel(lvl, world, Config{
		Players:   []PlayerConfig{{Name: "Tester", Team: TeamKeen}},
		YorpCount: 4,
		GargCount: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	start := map[ActorID]maths.Vec3{}
	for _, a := range s.Actors() {
		start[a.ID] = a.Position
	}
	const dt = float32(1.0 / 120.0)
	for i := 0; i < 120*10; i++ {

		s.SetCommand(0, Command{})
		s.Step(dt)

	}
	moved := 0
	for _, a := range s.Actors() {

		if a.Kind == KindKeen {
			continue
		}
		if a.Position.Sub(start[a.ID]).Length() > 2 {
			moved++
		}
		if a.Position.Y < -2 {
			t.Fatalf("%s fell out of the arena: %v", a.Kind, a.Position)
		}

	}
	if moved < 3 {
		t.Fatalf("only %d bots made progress in 10s", moved)
	}
	// Living actors should not remain overlapping at the end of a tick.
	actors := s.Actors()
	for i := 0; i < len(actors); i++ {
		for j := i + 1; j < len(actors); j++ {

			a, b := actors[i], actors[j]
			if a.Alive == false || b.Alive == false || verticalOverlap(a, b) == false {
				continue
			}
			minDist := profiles[a.Kind].Radius + profiles[b.Kind].Radius - 0.03
			dx, dz := a.Position.X-b.Position.X, a.Position.Z-b.Position.Z
			if dx*dx+dz*dz < minDist*minDist {
				t.Fatalf("%s and %s overlap at tick %d: %v / %v", a.Kind, b.Kind, s.tick, a.Position, b.Position)
			}

		}
	}

}

func TestHitscanDamagesAndKillsYorp(t *testing.T) {

	world := flatWorld()
	markers := []SpawnMarker{{Kind: KindKeen, Position: mathsV3(0, 0.05, 0)}}
	s, err := New(Config{Players: []PlayerConfig{{Name: "Aim", Team: TeamKeen}}}, world, levels.Rules{PogoAllowed: false}, mathsV3(0, 0.05, 0), markers)
	if err != nil {
		t.Fatal(err)
	}
	player := s.ActorByOwner(0)
	target := s.spawnActor(KindYorp, TeamAlien, -1, "Target", mathsV3(0, 0.05, -8), true)
	target.SpawnProtection = 0
	player.SpawnProtection = 0
	eye := player.Eye()
	to := target.Center().Sub(eye)
	yaw := float32(math.Atan2(float64(to.X), float64(-to.Z)))
	pitch := float32(math.Atan2(float64(to.Y), float64(math.Sqrt(float64(to.X*to.X+to.Z*to.Z)))))
	cmd := Command{Yaw: yaw, Pitch: pitch, Fire: true}
	const dt = float32(1.0 / 120.0)
	hitSawDirection := false
	for i := 0; i < 2; i++ {

		s.SetCommand(0, cmd)
		for _, ev := range s.Step(dt) {
			if ev.Type == EventHit && ev.Target == target.ID {

				hitSawDirection = true
				if ev.Direction.LengthSquared() < 0.5 || ev.Direction.Dot(AimDirection(yaw, pitch)) < 0.95 {
					t.Fatalf("hit event missing shot direction: %v", ev.Direction)
				}

			}
		}

	}
	if hitSawDirection == false {
		t.Fatal("no hit event carrying spray direction")
	}
	if target.Health != 40-34 {
		t.Fatalf("health after first shot = %d, want 6", target.Health)
	}
	// Cooldown: holding fire should not deal damage every tick.
	for i := 0; i < 6; i++ {

		s.SetCommand(0, cmd)
		s.Step(dt)

	}
	if target.Health != 6 {
		t.Fatalf("target took damage during cooldown: %d", target.Health)
	}
	killed := false
	for i := 0; i < 40 && killed == false; i++ {

		s.SetCommand(0, cmd)
		for _, ev := range s.Step(dt) {
			if ev.Type == EventKill && ev.Target == target.ID {

				killed = true
				if ev.Team != TeamKeen {
					t.Fatalf("kill credited to %s", ev.Team)
				}
				if ev.Direction.LengthSquared() < 0.5 {
					t.Fatalf("kill event missing direction: %v", ev.Direction)
				}

			}
		}

	}
	if killed == false || target.Alive {
		t.Fatalf("target was not killed: health=%d alive=%v", target.Health, target.Alive)
	}
	if s.Score(TeamKeen) != 1 {
		t.Fatalf("Keen score = %d, want 1", s.Score(TeamKeen))
	}
	// It should come back after its respawn timer.
	for i := 0; i < int(target.Profile().RespawnTime*120)+10; i++ {

		s.SetCommand(0, Command{})
		s.Step(dt)

	}
	if target.Alive == false || target.Health != target.MaxHealth {
		t.Fatalf("yorp did not respawn: alive=%v health=%d", target.Alive, target.Health)
	}

}

func TestActorCollisionSeparatesOverlaps(t *testing.T) {

	world := flatWorld()
	spawn := mathsV3(0, 0.05, 0)
	s, err := New(Config{Players: []PlayerConfig{{Name: "A"}, {Name: "B"}}}, world, levels.Rules{PogoAllowed: false}, spawn, nil)
	if err != nil {
		t.Fatal(err)
	}
	const dt = float32(1.0 / 120.0)
	for i := 0; i < 10; i++ {
		s.Step(dt)
	}
	a, b := s.ActorByOwner(0), s.ActorByOwner(1)
	if a == nil || b == nil {
		t.Fatal("missing players")
	}
	dx, dz := a.Position.X-b.Position.X, a.Position.Z-b.Position.Z
	minDist := profiles[KindKeen].Radius * 2
	if d := float32(math.Sqrt(float64(dx*dx + dz*dz))); d < minDist-0.03 {
		t.Fatalf("players still overlap: distance %v, want >= %v", d, minDist)
	}

}

func TestPredictorMatchesAuthoritativeMovement(t *testing.T) {

	world := flatWorld()
	spawn := mathsV3(0, 0.05, 0)
	s, err := New(Config{Players: []PlayerConfig{{Name: "Runner"}}}, world, levels.Rules{}, spawn, nil)
	if err != nil {
		t.Fatal(err)
	}
	auth := s.ActorByOwner(0)
	predictor := NewPredictor(world, *auth)
	const dt = float32(1.0 / 120.0)
	for i := 0; i < 300; i++ {

		cmd := Command{Forward: 1, Strafe: 0.4, Yaw: 0.7}
		if i == 60 || i == 61 || i == 200 {
			cmd.Jump = true
		}
		if i > 120 && i < 200 {

			cmd.Forward = 0
			cmd.Strafe = -1
			cmd.Yaw = -0.4

		}
		s.SetCommand(0, cmd)
		s.Step(dt)
		predictor.Step(cmd, dt)
		if d := auth.Position.Distance(predictor.Actor.Position); d > 0.02 {
			t.Fatalf("tick %d: predictor diverged by %v (auth=%v pred=%v)", i, d, auth.Position, predictor.Actor.Position)
		}

	}

}

func TestGargChargeDamagesKeen(t *testing.T) {

	world := flatWorld()
	spawn := mathsV3(0, 0.05, 0)
	markers := []SpawnMarker{
		{Kind: KindKeen, Position: spawn},
		{Kind: KindGarg, Position: mathsV3(0, 0.05, -12)},
	}
	s, err := New(Config{
		Players:   []PlayerConfig{{Name: "Bait"}},
		GargCount: 1,
	}, world, levels.Rules{PogoAllowed: false}, spawn, markers)
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.SpawnProtection = 0
	var garg *Actor
	for _, a := range s.Actors() {
		if a.Kind == KindGarg {

			garg = a
			a.SpawnProtection = 0

		}
	}
	if garg == nil {
		t.Fatal("no garg spawned")
	}
	startHealth := human.Health
	sawCharge := false
	const dt = float32(1.0 / 120.0)
	for i := 0; i < 120*4 && human.Health == startHealth; i++ {

		s.SetCommand(0, Command{})
		for _, ev := range s.Step(dt) {
			if ev.Type == EventChargeStart {
				sawCharge = true
			}
		}

	}
	if sawCharge == false {
		t.Fatal("garg never started its charge")
	}
	if human.Health >= startHealth {
		t.Fatalf("garg never damaged the Keen: health=%d", human.Health)
	}

}

func TestAlienFocusTracksTargetAndClears(t *testing.T) {

	world := flatWorld()
	s, err := New(Config{
		Players:   []PlayerConfig{{Name: "Tester", Team: TeamKeen}},
		YorpCount: 1, GargCount: 1,
	}, world, levels.Rules{}, maths.V3(0, 0.05, 5), nil)
	if err != nil {
		t.Fatal(err)
	}
	keen := s.ActorByOwner(0)
	if keen == nil {
		t.Fatal("missing keen actor")
	}
	s.Step(1.0 / 120.0)
	for _, a := range s.Actors() {

		if a.Kind == KindKeen {
			continue
		}
		if a.Focus != keen.ID+1 {
			t.Fatalf("%s focus=%d want keen %d", a.Kind, a.Focus, keen.ID+1)
		}

	}
	// Killing the focused target must clear stale focus on the next tick.
	keen.SpawnProtection = 0
	var attacker *Actor
	for _, a := range s.Actors() {
		if a.Kind == KindYorp {

			attacker = a
			break

		}
	}
	s.applyDamage(keen, attacker, 9999, false, keen.Center(), maths.V3(0, 0, -1))
	s.Step(1.0 / 120.0)
	for _, a := range s.Actors() {

		if a.Kind == KindKeen {
			continue
		}
		if a.Focus != 0 {
			t.Fatalf("%s kept dead focus %d", a.Kind, a.Focus)
		}

	}

}

func TestAlienYawTracksTargetAndMovement(t *testing.T) {

	world := flatWorld()
	s, err := New(Config{
		Players:   []PlayerConfig{{Name: "Tester", Team: TeamKeen}},
		YorpCount: 1, GargCount: 1,
	}, world, levels.Rules{}, maths.V3(0, 0.05, 5), nil)
	if err != nil {
		t.Fatal(err)
	}
	keen := s.ActorByOwner(0)
	// Separate the bots so their facing targets are well-defined.
	for _, a := range s.Actors() {
		switch a.Kind {

		case KindYorp:
			a.Position = maths.V3(-4, 0.05, 5)

		case KindGarg:
			a.Position = maths.V3(4, 0.05, 5)

		}
	}
	checkYaw := func(label string) {
		for _, a := range s.Actors() {

			if a.Kind == KindKeen {
				continue
			}
			dx := keen.Position.X - a.Position.X
			dz := keen.Position.Z - a.Position.Z
			want := YawFromDirection(maths.V3(dx, 0, dz))
			diff := a.Yaw - want
			for diff > math.Pi {
				diff -= 2 * math.Pi
			}
			for diff < -math.Pi {
				diff += 2 * math.Pi
			}
			if math.Abs(float64(diff)) > 0.05 {
				t.Fatalf("%s: %s yaw %.3f want %.3f (diff %.3f)", label, a.Kind, a.Yaw, want, diff)
			}

		}
	}
	s.Step(1.0 / 120.0)
	checkYaw("initial")
	// Move the human target to a different bearing and verify bots re-aim.
	// Disable Garg charge so it does not lock its facing to a previous dash.
	for _, a := range s.Actors() {
		if a.Kind == KindGarg {

			a.Charge = ChargeNone
			a.AttackCooldown = 999

		}
	}
	keen.Position = maths.V3(20, 0.05, -10)
	s.Step(1.0 / 120.0)
	checkYaw("moved")
	keen.Position = maths.V3(-5, 0.05, 20)
	for i := 0; i < 4; i++ {
		s.Step(1.0 / 120.0)
	}
	checkYaw("moved2")

}

func TestPredictorMatchesElevatorBodyCollision(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "predictor_elevator",
		Name:          "Predictor Elevator",
		Style:         "arena",
		Mode:          levels.ModeArena,
		Rules:         &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}},
			{ID: "elev", Type: "elevator", Transform: levels.TransformSpec{Position: levels.Vec3{2, 1, 0}}, Properties: []byte(`{"size":[2,2,2],"target_position":[2,1,0],"activation":"switch"}`)},
		},
	}
	sim, err := NewFromLevel(level, flatWorld(), Config{Players: []PlayerConfig{{Name: "Runner", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	auth := sim.ActorByOwner(0)
	auth.Position = maths.V3(0, 0.05, 0)
	predictor := NewPredictor(flatWorld(), *auth)
	predictor.SetElevators(sim.Elevators())
	const dt = float32(1.0 / 120.0)
	for i := 0; i < 180; i++ {

		cmd := Command{Forward: 1, Yaw: float32(math.Pi / 2)}
		sim.SetCommand(0, cmd)
		sim.Step(dt)
		predictor.SetElevators(sim.Elevators())
		predictor.Step(cmd, dt)
		if x := auth.Position.Distance(predictor.Actor.Position); x > 0.02 {
			t.Fatalf("tick %d: predictor diverged by %v (auth=%v pred=%v)", i, x, auth.Position, predictor.Actor.Position)
		}

	}

}
