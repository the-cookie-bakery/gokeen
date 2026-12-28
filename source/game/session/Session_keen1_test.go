package session

import "fmt"
import "gokeen/assets"
import "gokeen/levels"
import "math"
import "testing"

// TestKeen1Campaign drives the authored routes without pogo, with live patrols
// in the warehouse and a separate damage-driven encounter check in the finale.
func TestKeen1Campaign(t *testing.T) {

	if testing.Short() == true {
		t.Skip("full campaign traversal")
	}
	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 10; n++ {

		id := fmt.Sprintf("level%02d", n)
		t.Run(id, func(t *testing.T) {

			level, err := levels.LoadEmbedded(levels.LevelID(id), levels.StoreResolver{Store: store}, levels.BuiltinRegistry())
			if err != nil {
				t.Fatal(err)
			}
			world, err := WorldFromLevel(store, level)
			if err != nil {
				t.Fatal(err)
			}
			cfg := Config{Players: []PlayerConfig{{Name: "Pilot"}}}
			if n == 8 {
				cfg.RobotCount = 10
			}
			sim, err := NewFromLevel(level, world, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if n == 8 {
				sim.ApplyPlayerLoadout(0, 100, 999, true, 0)
			}
			if n == 10 {
				checkStronghold(t, sim)
			} else {
				driveKeenRoute(t, n, level, sim)
			}

		})

	}

}

// Exercise the real damage, wave and door systems separately from aiming AI.
func checkStronghold(t *testing.T, sim *Session) {

	a := sim.ActorByOwner(0)
	if len(sim.KeyDoors()) != 1 || sim.KeyDoors()[0].Open {
		t.Fatal("command door must start locked")
	}
	a.Position = sim.Rules.Encounter.Start.Vector()
	a.Position.Y = 1
	sim.Step(1.0 / 120)
	for i, count := range []int{10, 12, 10, 18} {

		wave, total, left := sim.WaveStatus()
		if wave != i+1 || total != 4 || left != count || sim.KeyDoors()[0].Open {
			t.Fatalf("wave %d/%d: %d alive, expected %d with locked exit", wave, total, left, count)
		}
		for _, bot := range sim.Actors() {
			if bot.Kind.IsVorticon() && bot.Alive {

				bot.SpawnProtection = 0
				sim.applyDamage(bot, a, 1000, false, bot.Position, bot.Position.Sub(a.Position).Normalize())

			}
		}
		sim.Step(1.0 / 120)

	}
	if sim.KeyDoors()[0].Open == false {
		t.Fatal("command gate stayed locked")
	}
	for _, door := range sim.Doors() {
		if door.ID == "exit" {
			a.Position = door.Position
		}
	}
	sim.Step(1.0 / 120)
	if tr := sim.TakeTransition(); tr == nil || tr.Done == false {
		t.Fatal("stronghold exit did not complete campaign")
	}

}

func driveKeenRoute(t *testing.T, n int, level *levels.Level, sim *Session) {

	player := sim.ActorByOwner(0)
	var transition *Transition
	move := func(x, z float32, jump, portal bool) {

		for tick := 0; tick < 800; tick++ {

			dx, dz := x-player.Position.X, z-player.Position.Z
			dist := float32(math.Hypot(float64(dx), float64(dz)))
			// A portal crossing moves the player to a different depth lane.
			if portal == true && dist > 15 {
				return
			}
			if portal == false && dist < .17 && player.Grounded && math.Hypot(float64(player.Velocity.X), float64(player.Velocity.Z)) < .45 {
				return
			}
			if player.Alive == false {
				t.Fatalf("died at %v heading to (%g,%g)", player.Position, x, z)
			}
			sim.SetCommand(0, Command{
				Yaw: float32(math.Atan2(float64(dx), float64(-dz))), Forward: min(1, dist*1.6),
				Jump: jump && player.Grounded && dist > .5,
			})
			sim.Step(1.0 / 120)
			if n == 8 {
				for _, actor := range sim.Actors() {
					if actor.Kind == KindRobot && actor.RobotState == RobotAim {
						t.Fatalf("patrol at %v detected player at %v", actor.Position, player.Position)
					}
				}
			}
			if transition = sim.TakeTransition(); transition != nil {
				return
			}

		}
		t.Fatalf("stuck at %v heading to (%g,%g), keys %d", player.Position, x, z, player.Keys)

	}
	walk := func(x, z float32) { move(x, z, false, false) }
	jump := func(x, z float32) { move(x, z, true, false) }
	stairs := func(x, direction float32) {

		walk(x-direction, -2)
		for i := float32(1); i < 6; i += 2 {
			jump(x+direction*i, -2)
		}
		walk(x+direction*8, -2)
		walk(x+direction*8, 2)
		for i := float32(5); i > 0; i -= 2 {
			jump(x+direction*i, 2)
		}
		walk(x-direction, 2)
		walk(x-direction, 0)

	}
	positions := make(map[string]levels.Vec3)
	for _, e := range level.Entities {
		positions[e.ID] = e.Transform.Position
	}
	visit := func(key, room string) {

		source := positions["to_"+key]
		x, z := source[0], positions["from_"+key][2]
		walk(x, 0)
		move(x, source[2], false, true)
		switch room {

		case "island":
			walk(x+4, z-1)
			jump(x+7.5, z-2)
			jump(x+11.5, z)
			jump(x+15.5, z+2)
			jump(x+21, z+1)
			walk(x+19, z+1)
			jump(x+15.5, z+2)
			jump(x+11.5, z)
			jump(x+7.5, z-2)
			jump(x+3, z-1)

		case "maze":
			walk(x+6, z)
			walk(x+6, z+2)
			walk(x+9, z+2)
			walk(x+9, z-2)
			walk(x+12, z-2)
			walk(x+13, z)
			walk(x+12, z-2)
			walk(x+9, z-2)
			walk(x+9, z+2)
			walk(x+6, z+2)
			walk(x+6, z)

		case "tunnel":
			walk(x+6, z)
			walk(x+7, z+2)
			walk(x+11, z+2)
			walk(x+13, z)
			walk(x+11, z+2)
			walk(x+7, z+2)
			walk(x+6, z)

		case "vault":
			walk(x+13, z)

		}
		if player.Keys&KeyMask(key) == 0 {
			t.Fatalf("missed card %s", key)
		}
		walk(x+2, z)
		move(x, z, false, true)
		walk(x, 0)

	}
	switch n {

	case 1:
		walk(10, 0)
		walk(11, -4.55)
		walk(20, -4.55)
		walk(24, -2.5)
		for x := float32(27); x <= 41; x += 2 {
			jump(x, -2.5)
		}
		walk(62, -2.5)
		jump(65, -2)
		jump(70, 0)
		jump(75, 2)
		jump(79, 2)
		walk(98, 2.5)
		jump(101, 3)
		jump(105, 3)
		walk(106.5, 3)
		jump(110, 1)
		walk(positions["summit"][0], 0)

	case 2:
		visit("a", "vault")
		walk(51, 0)
		jump(56, 0)
		visit("b", "island")

	case 3:
		visit("a", "island")
		walk(21, 0)
		jump(26, 0)
		stairs(42, 1)
		visit("b", "maze")
		walk(28, -1)
		walk(15, -1)
		stairs(0, -1)
		visit("c", "island")
		walk(16, 2)
		walk(35, 2)
		walk(38, 0)

	case 4:
		visit("a", "tunnel")
		walk(21, -2)
		jump(25, -2)
		walk(27, -2)
		jump(31, 0)
		walk(33, 0)
		jump(37, 2)
		walk(42, 2)
		visit("b", "island")
		walk(57, -3)
		for x := float32(59); x < 68; x += 2 {
			jump(x, -3)
		}
		walk(85, -3)
		visit("d", "tunnel")

	case 5:
		for i, room := range []string{"maze", "tunnel", "vault", "maze"} {

			x := float32(18 + 16*i)
			visit(string(rune('a'+i)), room)
			walk(x+3, 0)
			walk(x+3, 4)
			walk(x+6.6, 4)
			walk(x+6.6, -4)
			walk(x+11.6, -4)
			walk(x+11.6, 0)

		}

	case 6:
		visit("a", "island")
		walk(17, -1)
		jump(19, -1)
		jump(23, 0)
		jump(27, 1)
		jump(31, 2)
		walk(32.45, 2)
		walk(36, 2)
		visit("b", "vault")
		stairs(50, 1)
		visit("c", "maze")
		walk(33, -2)
		walk(17, -2)
		walk(16, 3)
		walk(8, 3)
		stairs(0, -1)
		visit("e", "island")
		walk(16, 2)
		walk(35, 2)
		walk(44, 0)

	case 7:
		visit("a", "island")
		walk(19, -2)
		for i := float32(0); i < 6; i++ {
			jump(21.5+3*i, i-2)
		}
		walk(41, 2)
		visit("b", "tunnel")
		stairs(60, 1)
		visit("c", "island")
		walk(39, 0)
		jump(34, 0)
		walk(29, 3)
		visit("e", "vault")
		stairs(0, -1)
		visit("f", "tunnel")
		walk(21, -2)
		walk(40, -2)
		visit("g", "maze")
		walk(56, 3)
		walk(60, 3)
		walk(64, -3)
		walk(70, 0)

	case 8:
		walk(4, 6)
		walk(15, 6)
		visit("a", "vault")
		walk(15, 6)
		walk(33, 6)
		walk(33, -6)
		walk(42, -6)
		visit("b", "maze")
		walk(42, -6)
		walk(60, -6)
		walk(60, 6)
		walk(69, 6)
		visit("c", "vault")
		walk(69, 6)
		walk(96, 6)
		walk(99.5, 6)
		walk(99.5, 0)
		if player.Magazine != 0 || player.Ammo != 0 {
			t.Fatal("armed in the warehouse")
		}

	case 9:
		visit("a", "island")
		for _, x := range []float32{20, 48} {

			walk(x-1, -1.5)
			jump(x+1, -1.5)
			jump(x+5, 1)
			jump(x+9, -.5)
			jump(x+13, 1)
			walk(x+16, 1)
			if x == 20 {
				visit("b", "vault")
			}

		}
		visit("c", "island")
		stairs(76, 1)
		visit("d", "tunnel")
		stairs(48, -1)
		walk(64, -3)
		stairs(76, 1)
		visit("f", "island")
		walk(47, 0)
		jump(42, 0)
		visit("g", "maze")
		stairs(0, -1)
		walk(12, 3)
		walk(24, 0)
		walk(29, 0)
		jump(34, 0)
		walk(48, 0)
		jump(53, 0)
		walk(78, 0)

	}
	if n != 1 {
		walk(positions["exit"][0], 0)
	}
	next := ""
	if n < 10 {
		next = fmt.Sprintf("level%02d", n+1)
	}
	if transition == nil || transition.Level != next || transition.Done != (n == 10) {
		t.Fatalf("unexpected exit: %+v", transition)
	}
	for _, door := range sim.KeyDoors() {
		if door.Open == false {
			t.Errorf("bypassed lock %s", door.ID)
		}
	}
	if player.Keys != 0 || (n != 1 && sim.CheckpointID(player.ID) == "") {
		t.Fatalf("unused keys %d or missing checkpoint", player.Keys)
	}

}
