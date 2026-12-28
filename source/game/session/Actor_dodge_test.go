package session

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/levels"
import "testing"

func TestDodgeMovementAndPrediction(t *testing.T) {

	const dt = 1.0 / 120
	for _, tc := range []struct {
		forward, strafe float32
		direction       uint8
		end             maths.Vec3
	}{
		{1, 0, DodgeForward, maths.V3(0, 0, -4)},
		{-1, 0, DodgeBackward, maths.V3(0, 0, 4)},
		{0, -1, DodgeLeft, maths.V3(-4, 0, 0)},
		{0, 1, DodgeRight, maths.V3(4, 0, 0)},
		{1, 1, DodgeForward, maths.V3(1, 0, -1).Normalize().Scale(4)},
	} {

		world := flatWorld()
		s, err := New(Config{Players: []PlayerConfig{{Name: "Keen"}}}, world, levels.Rules{}, maths.Vec3{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		a := s.ActorByOwner(0)
		a.Grounded, a.PogoEnabled = true, true
		a.Magazine = 5
		predict := NewPredictor(world, *a)
		cmd := Command{Dodge: true, Forward: tc.forward, Strafe: tc.strafe, Fire: true, Jump: true}
		for tick := 0; tick < 48; tick++ {

			s.SetCommand(0, cmd)
			s.Step(dt)
			predict.Step(cmd, dt)
			if a.Dodge.Direction != tc.direction || a.Evading() != (tick < 36) || a.SpecialActive || a.Grounded == false || a.Magazine != 5 {
				t.Fatalf("tick %d, input %+v, actor %+v", tick, tc, a)
			}
			if predict.Actor.Dodge != a.Dodge || predict.Actor.Position.Sub(a.Position).Length() > .001 {
				t.Fatalf("prediction diverged at tick %d", tick)
			}
			// Turn, release movement, try to equip the pogo and start a reload.
			cmd = Command{Dodge: true, Yaw: 1.7, Special: true, Reload: true}

		}
		if a.Position.Sub(tc.end).Length() > .005 || a.Reloading == false {
			t.Fatalf("end %v, want %v while reloading", a.Position, tc.end)
		}
		for tick := 48; tick < 180; tick++ {

			cmd = Command{Dodge: tick != 49, Strafe: 1}
			s.SetCommand(0, cmd)
			s.Step(dt)
			if a.Dodge.Remaining > 0 {
				t.Fatalf("repeated dodge at tick %d", tick)
			}

		}
		if a.Magazine != a.Weapon.Magazine {
			t.Fatal("reload did not complete")
		}
		s.SetCommand(0, Command{})
		s.Step(dt)
		s.SetCommand(0, Command{Forward: 1, Dodge: true})
		s.Step(dt)
		if a.Evading() == false {
			t.Fatal("fresh Alt press did not start a second roll")
		}

	}

}

func TestDodgeCombat(t *testing.T) {

	s, err := New(Config{Players: []PlayerConfig{{Name: "Front"}, {Name: "Behind"}}}, flatWorld(), levels.Rules{}, maths.Vec3{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	front, behind := s.ActorByOwner(0), s.ActorByOwner(1)
	front.Position, behind.Position = maths.Vec3{}, maths.V3(0, 0, -2)
	front.SpawnProtection, behind.SpawnProtection = 0, 0
	front.Grounded = true
	front.movementInput(Command{Dodge: true, Strafe: 1}, 1.0/120)
	grunt := s.spawnActor(KindVorticonGrunt, TeamAlien, -1, "Shooter", maths.V3(0, 0, 6), true)
	s.vorticonAttack(grunt, front, 6)
	if front.Health != 100 || behind.Health != 100-VorticonAttackDamage {
		t.Fatalf("shot did not pass through: %d / %d", front.Health, behind.Health)
	}
	s.plasma = []plasmaBolt{{owner: grunt.ID, pos: maths.V3(0, .8, 1), dir: maths.V3(0, 0, -1), remaining: 8}}
	for i := 0; i < 30; i++ {
		s.advancePlasma(1.0 / 120)
	}
	if front.Health != 100 || behind.Health != 100-VorticonAttackDamage-8 {
		t.Fatalf("plasma did not pass through: %d / %d", front.Health, behind.Health)
	}
	if s.applyDamage(front, grunt, 5, false, front.Center(), maths.Vec3{}) != 0 {
		t.Fatal("melee hit during evasion")
	}
	front.Dodge.Remaining = .05
	s.vorticonAttack(grunt, front, 6)
	if front.Health != 100-VorticonAttackDamage {
		t.Fatal("recovery should be vulnerable")
	}

}

func TestDodgeLevelWallAndRestrictions(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	level, err := levels.LoadEmbedded("dodge_test", levels.StoreResolver{Store: store}, levels.BuiltinRegistry())
	if err != nil {
		t.Fatal(err)
	}
	world, err := WorldFromLevel(store, level)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewFromLevel(level, world, Config{Players: []PlayerConfig{{Name: "Runner"}}})
	if err != nil {
		t.Fatal(err)
	}
	a := s.ActorByOwner(0)
	a.Position, a.Grounded = maths.V3(0, 1, 0), true
	cmd := Command{Dodge: true, Forward: 1}
	s.SetCommand(0, cmd)
	for i := 0; i < 48; i++ {
		s.Step(1.0 / 120)
	}
	if a.Position.Z < -1.71 || a.Position.Z > -1.65 {
		t.Fatalf("expected to stop at the divider, got %v", a.Position)
	}
	for _, actor := range []Actor{
		{Alive: true, Kind: KindKeen},
		{Alive: true, Kind: KindKeen, Grounded: true, SpecialActive: true, PogoEnabled: true},
		{Alive: true, Kind: KindYorp, Grounded: true},
	} {

		actor.movementInput(cmd, 1.0/120)
		if actor.Dodge.Remaining > 0 {
			t.Fatalf("unexpected roll: %+v", actor)
		}

	}

}
