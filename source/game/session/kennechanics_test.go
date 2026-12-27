package session

import maths "gokeen/engine/mathematics"
import "gokeen/game/components"
import "gokeen/levels"
import "math"
import "testing"

func keenTestLevel(entities []levels.EntitySpec, tiles []levels.TileSpec) *levels.Level {

	lvl := testLevel(entities)
	lvl.Tiles = tiles
	return lvl

}

func TestSessionPickupKeyAndKeyDoor(t *testing.T) {

	lvl := keenTestLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{2.5, 0.05, 0.5}, 90, levels.SpawnProps{Slot: 1}),
		entity("key", "pickup", [3]float32{2.5, 0.05, 0.5}, 0, levels.PickupProps{Item: "blue_key"}),
		entity("door", "key_door", [3]float32{4, 0.05, 0.5}, 0, levels.KeyDoorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{1, 3, 1}},
			Key:         "blue",
		}),
	}, nil)
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.Position = maths.V3(2.5, 0.05, 0.5)
	sawPickup := false
	for _, ev := range s.Step(1.0 / 120.0) {
		if ev.Type == EventPickup {
			sawPickup = true
		}
	}
	if sawPickup == false || human.Keys&KeyBlue == 0 || human.PickupScore != 100 {
		t.Fatalf("pickup missing: event=%v keys=%d score=%d", sawPickup, human.Keys, human.PickupScore)
	}
	// Walk into the locked door; carrying the key consumes it and opens the door.
	human.Position = maths.V3(2.9, 0.05, 0.5)
	sawDoor := false
	for i := 0; i < 180; i++ {

		s.SetCommand(0, Command{Forward: 1, Yaw: float32(math.Pi / 2)})
		for _, ev := range s.Step(1.0 / 120.0) {
			if ev.Type == EventDoorOpen {
				sawDoor = true
			}
		}

	}
	if sawDoor == false || human.Keys != 0 || firstKeyDoor(t, s).Open == false {
		t.Fatalf("door did not open with key: event=%v keys=%d open=%v x=%v", sawDoor, human.Keys, firstKeyDoor(t, s).Open, human.Position.X)
	}
	if human.Position.X <= 4.2 {
		t.Fatalf("player did not pass through opened door: x=%v", human.Position.X)
	}

}

func TestSessionLockedDoorBlocksWithoutKey(t *testing.T) {

	lvl := keenTestLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{2.5, 0.05, 0.5}, 90, levels.SpawnProps{Slot: 1}),
		entity("door", "key_door", [3]float32{4, 0.05, 0.5}, 0, levels.KeyDoorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{1, 3, 1}},
			Key:         "red",
		}),
	}, nil)
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	for i := 0; i < 120; i++ {

		s.SetCommand(0, Command{Forward: 1, Yaw: float32(math.Pi / 2)})
		s.Step(1.0 / 120.0)

	}
	if human.Position.X > 3.2 {
		t.Fatalf("player passed locked door without key: x=%v", human.Position.X)
	}
	if firstKeyDoor(t, s).Open == true {
		t.Fatal("locked door opened without key")
	}

}

func TestSessionSwitchOpensDoorAndTogglesElevator(t *testing.T) {

	lvl := keenTestLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0.5, 0.05, 0.5}, 0, levels.SpawnProps{Slot: 1}),
		entity("door", "key_door", [3]float32{4, 0.05, 0.5}, 0, levels.KeyDoorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{1, 3, 1}},
			Key:         "green",
		}),
		entity("switch_door", "switch", [3]float32{0.5, 0.05, 0.5}, 0, levels.SwitchProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{1, 2, 1}},
			Link:        "door",
		}),
		entity("elev", "elevator", [3]float32{8, 0.5, 0}, 0, levels.ElevatorProps{
			VolumeProps:    levels.VolumeProps{Size: &levels.Vec3{2, 1, 2}},
			TargetPosition: levels.Vec3{8, 3.5, 0}, Speed: 2, Wait: 0.5,
		}),
		entity("switch_elev", "switch", [3]float32{1.5, 0.05, 0.5}, 0, levels.SwitchProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{1, 2, 1}},
			Link:        "elev",
		}),
	}, nil)
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	sawSwitch, sawDoor := false, false
	for _, ev := range s.Step(1.0 / 120.0) {

		if ev.Type == EventSwitch {
			sawSwitch = true
		}
		if ev.Type == EventDoorOpen {
			sawDoor = true
		}

	}
	if sawSwitch == false || sawDoor == false || firstKeyDoor(t, s).Open == false {
		t.Fatalf("switch did not open door: switch=%v door=%v open=%v", sawSwitch, sawDoor, firstKeyDoor(t, s).Open)
	}
	human.Position = maths.V3(1.5, 0.05, 0.5)
	s.Step(1.0 / 120.0)
	if firstElevator(t, s).State != components.ElevatorMoving {
		t.Fatalf("switch did not start elevator trip: state=%v", firstElevator(t, s).State)
	}

}

func TestSessionElevatorCarriesActor(t *testing.T) {

	lvl := keenTestLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{8, 1.05, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("elev", "elevator", [3]float32{8, 0.5, 0}, 0, levels.ElevatorProps{
			VolumeProps:    levels.VolumeProps{Size: &levels.Vec3{2, 1, 2}},
			TargetPosition: levels.Vec3{8, 3.5, 0}, Speed: 2, Wait: 0,
		}),
	}, nil)
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	for i := 0; i < 60; i++ {

		s.SetCommand(0, Command{})
		s.Step(1.0 / 120.0)

	}
	e := firstElevator(t, s)
	top := e.Position.Y + e.Size.Y*0.5
	if e.Position.Y < 1.4 {
		t.Fatalf("elevator did not move: %+v", e.Position)
	}
	if math.Abs(float64(human.Position.Y-top)) > 0.06 {
		t.Fatalf("actor not carried on elevator: actorY=%v elevatorTop=%v", human.Position.Y, top)
	}
	if human.Grounded == false {
		t.Fatal("actor standing on elevator is not grounded")
	}

}

func TestElevatorLandingActivatesAndJumpPreservesMomentum(t *testing.T) {

	lvl := keenTestLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0, 0.05, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("elev", "elevator", [3]float32{10, 0.5, 0}, 0, levels.ElevatorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{2, 1, 2}},
			Path: []levels.ElevatorWaypoint{
				{Position: levels.Vec3{10, 0.5, -8}, Wait: 0},
				{Position: levels.Vec3{10, 0.5, -16}, Wait: 0},
			},
			Activation: levels.ElevatorActivationRider, Mode: levels.ElevatorModePingPong,
			Speed: 4, Wait: 0,
		}),
	}, nil)
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.SpawnProtection = 0
	e := firstElevator(t, s)
	if e.State != components.ElevatorIdle {
		t.Fatal("rider elevator should begin idle")
	}
	// Put the player on the platform top. First tick detects support and starts
	// the trip; subsequent ticks carry the rider.
	human.Position = maths.V3(10, 1.05, 0)
	s.SetCommand(0, Command{})
	s.Step(1.0 / 120.0)
	if e.State != components.ElevatorMoving {
		t.Fatalf("landing did not activate elevator: state=%v", e.State)
	}
	for i := 0; i < 60; i++ {

		s.SetCommand(0, Command{})
		s.Step(1.0 / 120.0)

	}
	if e.Velocity.Z > -3.5 {
		t.Fatalf("elevator did not reach travel speed: vel=%v", e.Velocity)
	}
	if math.Abs(float64(human.Position.Y-(e.Position.Y+0.5))) > 0.08 {
		t.Fatalf("rider not carried: actor=%v elevator=%v", human.Position, e.Position)
	}
	// Jump off while moving. The platform's horizontal velocity becomes
	// inherited momentum and is not erased by releasing input.
	human.Position.Y = e.Position.Y + 0.5
	beforeZ := human.Position.Z
	s.SetCommand(0, Command{Jump: true, Yaw: 0})
	s.Step(1.0 / 120.0)
	if human.Momentum.Z > -2.5 {
		t.Fatalf("jump did not inherit platform momentum: %v", human.Momentum)
	}
	s.SetCommand(0, Command{Yaw: 0})
	for i := 0; i < 24; i++ {
		s.Step(1.0 / 120.0)
	}
	if human.Momentum.Z > -2.0 {
		t.Fatalf("air momentum decayed too aggressively: %v", human.Momentum)
	}
	if human.Position.Z > beforeZ-0.7 {
		t.Fatalf("jump did not carry actor along platform direction: z %v -> %v", beforeZ, human.Position.Z)
	}
	if e.State == components.ElevatorIdle {
		t.Fatal("platform stopped when rider jumped off")
	}

}

func TestSessionPoleClimbAndHazardTile(t *testing.T) {

	lvl := keenTestLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0.5, 0.05, 0.5}, 0, levels.SpawnProps{Slot: 1}),
	}, []levels.TileSpec{
		{ID: "pole_1", Kind: levels.TilePole, Position: levels.Vec3{0, 0, 0}, Rotation: levels.Euler{}},
		{ID: "pole_2", Kind: levels.TilePole, Position: levels.Vec3{0, 1, 0}, Rotation: levels.Euler{}},
		{ID: "pole_3", Kind: levels.TilePole, Position: levels.Vec3{0, 2, 0}, Rotation: levels.Euler{}},
		{ID: "hazard_1", Kind: levels.TileHazard, Position: levels.Vec3{3, 0, 0}, Rotation: levels.Euler{}},
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	for i := 0; i < 60; i++ {

		s.SetCommand(0, Command{Climb: 1})
		s.Step(1.0 / 120.0)

	}
	if human.Position.Y < 1.5 {
		t.Fatalf("pole climb failed: y=%v", human.Position.Y)
	}
	human.SpawnProtection = 0
	human.Position = maths.V3(3.5, 0.05, 0.5)
	sawHazard := false
	for _, ev := range s.Step(1.0 / 120.0) {
		if ev.Type == EventHazard && ev.Actor == human.ID {
			sawHazard = true
		}
	}
	if sawHazard == false || human.Alive || human.RespawnTimer <= 0 {
		t.Fatalf("hazard tile did not kill actor: event=%v alive=%v timer=%v", sawHazard, human.Alive, human.RespawnTimer)
	}

}

func firstKeyDoor(t *testing.T, s *Session) *components.KeyDoor {

	t.Helper()
	values := s.ecs.Store[components.KeyDoor]().Values()
	if len(values) == 0 {
		t.Fatal("missing key door component")
	}
	return values[0]

}

func firstElevator(t *testing.T, s *Session) *components.Elevator {

	t.Helper()
	values := s.ecs.Store[components.Elevator]().Values()
	if len(values) == 0 {
		t.Fatal("missing elevator component")
	}
	return values[0]

}

func TestSessionAllEightKeycardsAndDoorViews(t *testing.T) {

	ids := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	bits := []uint8{KeyCardA, KeyCardB, KeyCardC, KeyCardD, KeyCardE, KeyCardF, KeyCardG, KeyCardH}
	for i, id := range ids {

		lvl := keenTestLevel([]levels.EntitySpec{
			entity("keen_1", "keen_spawn", [3]float32{2, 1, 0}, 90, levels.SpawnProps{Slot: 1}),
			entity("key", "pickup", [3]float32{2, 1, 0}, 0, levels.PickupProps{Item: "keycard_" + id}),
			entity("door", "key_door", [3]float32{4, 2, 0}, 180, levels.KeyDoorProps{
				VolumeProps: levels.VolumeProps{Size: &levels.Vec3{1, 3, 1}},
				Key:         id,
			}),
		}, nil)
		s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		human := s.ActorByOwner(0)
		human.Position = maths.V3(2, 1, 0)
		s.Step(1.0 / 120.0)
		if human.Keys&bits[i] == 0 {
			t.Fatalf("card %s did not set key bit (keys=%d)", id, human.Keys)
		}
		pickups := s.Pickups()
		saw_card := false
		for _, p := range pickups {
			if p.ID == "key" && p.Card == id && p.Collected == true {
				saw_card = true
			}
		}
		if saw_card == false {
			t.Fatalf("card %s missing from pickup views: %+v", id, pickups)
		}
		doors := s.KeyDoors()
		if len(doors) != 1 || doors[0].Card != id || doors[0].Yaw < 3.14 || doors[0].Yaw > 3.15 || doors[0].Open == true {
			t.Fatalf("card %s door view = %+v", id, doors)
		}
		human.Position = maths.V3(3.2, 1, 0)
		saw_open := false
		for tick := 0; tick < 180; tick++ {

			s.SetCommand(0, Command{Forward: 1, Yaw: float32(math.Pi / 2)})
			for _, ev := range s.Step(1.0 / 120.0) {
				if ev.Type == EventDoorOpen && ev.Name == "door" {
					saw_open = true
				}
			}

		}
		if saw_open == false || human.Keys&bits[i] != 0 || firstKeyDoor(t, s).Open == false {
			t.Fatalf("card %s did not open matching door: open=%v keys=%d", id, saw_open, human.Keys)
		}

	}

}
