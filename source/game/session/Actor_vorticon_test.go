package session

import maths "gokeen/engine/mathematics"
import "gokeen/levels"
import "testing"

func TestVorticonCombatRoles(t *testing.T) {
	for _, tc := range []struct {
		kind   ActorKind
		config Config
		event  EventType
		leaps  bool
	}{
		{KindVorticonGuard, Config{VorticonCount: 1}, EventVorticonSlash, true},
		{KindVorticonGrunt, Config{VorticonGruntCount: 1}, EventShot, false},
		{KindVorticonNinja, Config{VorticonNinjaCount: 1}, EventVorticonSlash, true},
		{KindVorticonWoman, Config{VorticonWomanCount: 1}, EventVorticonSpit, false},
	} {
		t.Run(tc.kind.String(), func(t *testing.T) {

			spawn := mathsV3(0, .05, 0)
			tc.config.Players = []PlayerConfig{{Name: "Keen"}}
			s, err := New(tc.config, flatWorld(), levels.Rules{}, spawn, []SpawnMarker{
				{Kind: KindKeen, Position: spawn},
				{Kind: tc.kind, Position: mathsV3(0, .05, -4.7), Yaw: maths.Pi},
			})
			if err != nil {
				t.Fatal(err)
			}
			player := s.ActorByOwner(0)
			player.SpawnProtection = 0
			var bot *Actor
			for _, a := range s.Actors() {
				if a.Kind == tc.kind {
					bot = a
				}
			}
			if bot == nil || bot.Profile().JumpSpeed <= 0 {
				t.Fatal("missing jump-capable Vorticon")
			}
			attacked, jumped, burns := false, false, 0
			for i := 0; i < 312; i++ {

				for _, ev := range s.Step(1.0 / 120) {
					if ev.Actor == bot.ID && ev.Target == player.ID {

						if ev.Type == tc.event {
							attacked = true
						}
						if ev.Type == EventBurn {
							burns++
						}

					}
				}
				jumped = jumped || bot.Velocity.Y > 1

			}
			if attacked == false || jumped != tc.leaps || player.Health >= player.MaxHealth {
				t.Fatalf("attack=%v jump=%v health=%d", attacked, jumped, player.Health)
			}
			if tc.kind == KindVorticonWoman && burns != 4 {
				t.Fatalf("got %d burn ticks, want 4", burns)
			}

		})
	}
}

func TestVorticonSpawnsAndShootsKeen(t *testing.T) {

	world := flatWorld()
	spawn := mathsV3(0, 0.05, 0)
	markers := []SpawnMarker{
		{Kind: KindKeen, Position: spawn},
		{Kind: KindVorticonGrunt, Position: mathsV3(0, 0.05, -9), Yaw: maths.Pi},
	}
	s, err := New(Config{
		Players:            []PlayerConfig{{Name: "Bait"}},
		VorticonGruntCount: 1,
	}, world, levels.Rules{PogoAllowed: false}, spawn, markers)
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.SpawnProtection = 0
	var vort *Actor
	for _, a := range s.Actors() {
		if a.Kind == KindVorticonGrunt {

			vort = a
			a.SpawnProtection = 0

		}
	}
	if vort == nil {
		t.Fatal("no vorticon spawned")
	}
	startHealth := human.Health
	sawShot := false
	const dt = float32(1.0 / 120.0)
	for i := 0; i < 120*3 && human.Health == startHealth; i++ {

		s.SetCommand(0, Command{})
		for _, ev := range s.Step(dt) {
			if ev.Type == EventShot && ev.Actor == vort.ID && ev.Target == human.ID {
				sawShot = true
			}
		}

	}
	if sawShot == false {
		t.Fatal("vorticon never fired at Keen")
	}
	if human.Health >= startHealth {
		t.Fatalf("vorticon shot did not damage Keen: health=%d", human.Health)
	}

}

func TestRobotFiresPlasmaBurstAndDamagesKeen(t *testing.T) {

	spawn := mathsV3(0, .05, 0)
	s, err := New(Config{Players: []PlayerConfig{{Name: "Keen"}}, RobotCount: 1}, flatWorld(), levels.Rules{}, spawn, []SpawnMarker{
		{Kind: KindKeen, Position: spawn}, {Kind: KindRobot, Position: mathsV3(0, .05, -8), Yaw: maths.Pi},
	})
	if err != nil {
		t.Fatal(err)
	}
	player := s.ActorByOwner(0)
	player.SpawnProtection = 0
	var bot *Actor
	for _, a := range s.Actors() {
		if a.Kind == KindRobot {
			bot = a
		}
	}
	fired, hits := 0, 0
	for i := 0; i < 360; i++ {
		for _, ev := range s.Step(1.0 / 120) {

			if ev.Actor == bot.ID && ev.Type == EventPlasma {
				fired++
			}
			if ev.Actor == bot.ID && ev.Type == EventPlasmaImpact && ev.Target == player.ID {
				hits++
			}

		}
	}
	if fired < 3 || fired > 6 || hits < 2 || player.Health >= player.MaxHealth {
		t.Fatalf("fired=%d hits=%d health=%d/%d", fired, hits, player.Health, player.MaxHealth)
	}

}

func TestGruntAlertsOnceBeforeAimingAndLosesSight(t *testing.T) {

	const dt = 1.0 / 120
	spawn := mathsV3(0, .05, 8)
	s, err := New(Config{Players: []PlayerConfig{{Name: "Keen"}}, VorticonGruntCount: 1}, flatWorld(), levels.Rules{}, spawn, []SpawnMarker{
		{Kind: KindKeen, Position: spawn},
		{Kind: KindVorticonGrunt, Position: mathsV3(0, .05, 0)},
	})
	if err != nil {
		t.Fatal(err)
	}
	keen, grunt := s.ActorByOwner(0), s.Actor(1)
	keen.SpawnProtection = 0
	s.Step(dt)
	if grunt.Focus != 0 || grunt.AlertTimer != 0 || keen.Health != keen.MaxHealth {
		t.Fatal("grunt engaged a player behind it")
	}
	keen.Position.Z = -8
	s.Step(dt)
	if grunt.Focus != keen.ID+1 || grunt.AlertTimer <= 0 || keen.AlertTimer <= 0 {
		t.Fatal("acquisition did not alert both actors")
	}
	for i := 0; i < 96; i++ {
		s.Step(dt)
	}
	if grunt.AlertTimer != 0 || keen.AlertTimer != 0 || keen.Health != keen.MaxHealth || grunt.AttackCooldown <= 0 {
		t.Fatal("expected laser aim between the one-shot alert and first shot")
	}
	keen.Position.Z = 8
	for i := 0; i < 60; i++ {
		s.Step(dt)
	}
	if grunt.Focus != 0 || keen.Health != keen.MaxHealth {
		t.Fatal("grunt fired after losing sight")
	}
	keen.Position.Z = -8
	s.Step(dt)
	if grunt.AlertTimer <= 0 {
		t.Fatal("reacquisition did not restart alert")
	}

}
