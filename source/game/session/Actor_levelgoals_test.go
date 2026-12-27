package session

import maths "gokeen/engine/mathematics"
import "gokeen/levels"
import "encoding/json"
import "math"
import "testing"

func testLevel(entities []levels.EntitySpec) *levels.Level {
	return &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "test",
		Name:          "Test",
		Environment:   levels.Environment{Ambient: levels.RGBColor{}},
		Rules:         &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Spawn:         levels.Spawn{Position: levels.Vec3{0, 0.05, 0}, Rotation: levels.Euler{}},
		Entities:      entities,
	}
}

func entity(id, typ string, pos [3]float32, yawDeg float32, props any) levels.EntitySpec {

	raw, _ := json.Marshal(props)
	if props == nil {
		raw = json.RawMessage(`{}`)
	}
	return levels.EntitySpec{
		ID:   id,
		Type: typ,
		Transform: levels.TransformSpec{
			Position: levels.Vec3{pos[0], pos[1], pos[2]},
			Rotation: levels.Euler{0, yawDeg, 0},
		},
		Properties: raw,
	}

}

func TestCoopSpawnSlotsChooseExplicitMarkers(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{1, 0.05, 0}, 90, levels.SpawnProps{Slot: 1}),
		entity("keen_2", "keen_spawn", [3]float32{5, 0.05, 0}, 0, levels.SpawnProps{Slot: 2}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}, {Name: "P2"}}})
	if err != nil {
		t.Fatal(err)
	}
	p1 := s.ActorByOwner(0)
	p2 := s.ActorByOwner(1)
	if p1 == nil || p2 == nil {
		t.Fatal("missing human actors")
	}
	if p1.Position != maths.V3(1, 0.05, 0) || p2.Position != maths.V3(5, 0.05, 0) {
		t.Fatalf("spawn positions: p1=%v p2=%v", p1.Position, p2.Position)
	}
	if math.Abs(float64(p1.Yaw-maths.Pi/2)) > 1e-4 {
		t.Fatalf("p1 yaw=%v want %v", p1.Yaw, maths.Pi/2)
	}

}

func TestEntrySpawnMovesFirstPlayer(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{1, 0.05, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("entry", "transport_door", [3]float32{7, 0.05, -2}, 45, levels.TransportDoorProps{
			TargetPosition: &levels.Vec3{0, 0, 0},
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{
		Players:    []PlayerConfig{{Name: "P1"}},
		EntrySpawn: "entry",
	})
	if err != nil {
		t.Fatal(err)
	}
	p1 := s.ActorByOwner(0)
	if p1.Position != maths.V3(7, 0.05, -2) {
		t.Fatalf("entry spawn position = %v", p1.Position)
	}
	if math.Abs(float64(p1.Yaw-maths.Pi/4)) > 1e-4 {
		t.Fatalf("entry yaw=%v want %v", p1.Yaw, maths.Pi/4)
	}

}

func TestCheckpointSavesStateAndRespawnsThere(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0, 0.05, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("cp_1", "checkpoint", [3]float32{4, 0.05, 0}, 30, levels.CheckpointProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.Position = maths.V3(4, 0.05, 0)
	human.Magazine = 7
	human.Health = 80
	human.SpawnProtection = 0
	sawCheckpoint := false
	for _, ev := range s.Step(1.0 / 120.0) {
		if ev.Type == EventCheckpoint && ev.Actor == human.ID {
			sawCheckpoint = true
		}
	}
	if sawCheckpoint == false || s.CheckpointID(human.ID) != "cp_1" {
		t.Fatalf("checkpoint not activated: event=%v id=%q", sawCheckpoint, s.CheckpointID(human.ID))
	}
	human.Position = maths.V3(12, 0.05, 0)
	human.Alive = false
	human.RespawnTimer = 0.001
	s.Step(1.0 / 120.0)
	if human.Alive == false {
		t.Fatal("player did not respawn")
	}
	if math.Abs(float64(human.Position.X-4)) > 0.01 || math.Abs(float64(human.Position.Z)) > 0.01 || human.Position.Y < -0.1 {
		t.Fatalf("respawn position = %v, want checkpoint", human.Position)
	}
	if human.Health != 80 || human.Magazine != 7 {
		t.Fatalf("saved state not restored: health=%d magazine=%d", human.Health, human.Magazine)
	}

}

func TestTransportDoorTeleportsAndCooldownPreventsPingPong(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0, 0.05, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("door_a", "transport_door", [3]float32{-4, 0.05, 0}, 0, levels.TransportDoorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:        "door_b", Cooldown: 0.05,
			ExitPosition: &levels.Vec3{-6, 0.05, 0},
			ExitRotation: &levels.Euler{0, 0, 0},
		}),
		entity("door_b", "transport_door", [3]float32{4, 0.05, 0}, 180, levels.TransportDoorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:        "door_a", Cooldown: 0.05,
			ExitPosition: &levels.Vec3{6, 0.05, 0},
			ExitRotation: &levels.Euler{0, 180, 0},
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.Position = maths.V3(-4, 0.05, 0)
	s.SetCommand(0, Command{Yaw: maths.Pi}) // walk straight into door_a (+Z)
	sawTeleport := false
	for _, ev := range s.Step(1.0 / 120.0) {
		if ev.Type == EventTeleport && ev.Actor == human.ID {
			sawTeleport = true
		}
	}
	if sawTeleport == false {
		t.Fatal("no teleport event")
	}
	if math.Abs(float64(human.Position.X-6)) > 0.01 || math.Abs(float64(human.Position.Z)) > 0.01 {
		t.Fatalf("teleport destination = %v", human.Position)
	}
	if math.Abs(float64(wrapAngle(human.Yaw-maths.Pi))) > 1e-4 {
		t.Fatalf("teleport yaw = %v want pi", human.Yaw)
	}
	// Arrival is outside door_b, so standing there does not bounce back.
	s.Step(1.0 / 120.0)
	if math.Abs(float64(human.Position.X-6)) > 0.01 {
		t.Fatalf("actor bounced back immediately: %v", human.Position)
	}
	// Step into door_b and emerge from door_a's exit gateway.
	human.Position = maths.V3(4, 0.05, 0)
	s.SetCommand(0, Command{Yaw: 0}) // walk straight into door_b (-Z)
	s.Step(1.0 / 120.0)
	if math.Abs(float64(human.Position.X+6)) > 0.01 || math.Abs(float64(human.Position.Z)) > 0.01 {
		t.Fatalf("return teleport failed: %v", human.Position)
	}
	if math.Abs(float64(human.Yaw)) > 1e-4 {
		t.Fatalf("return yaw = %v want 0", human.Yaw)
	}

}

func wrapAngle(a float32) float32 {
	return float32(math.Atan2(math.Sin(float64(a)), math.Cos(float64(a))))
}

func TestTransportDoorPreservesDiagonalFacing(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0, 0.05, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("door_a", "transport_door", [3]float32{-4, 1, 0}, -90, levels.TransportDoorProps{
			VolumeProps:  levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:         "door_b",
			ExitPosition: &levels.Vec3{-6, 0, 0}, ExitRotation: &levels.Euler{0, -90, 0},
		}),
		entity("door_b", "transport_door", [3]float32{4, 1, 0}, 90, levels.TransportDoorProps{
			VolumeProps:  levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:         "door_a",
			ExitPosition: &levels.Vec3{6, 0, 0}, ExitRotation: &levels.Euler{0, 90, 0},
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	const diagonal = float32(math.Pi / 4) // +X/-Z, entering door_a from its front-left diagonal
	human.Position = maths.V3(-4, 0, 0)
	s.SetCommand(0, Command{Yaw: diagonal})
	var teleported bool
	var eventDir maths.Vec3
	for _, e := range s.Step(1.0 / 120.0) {
		if e.Type == EventTeleport && e.Actor == human.ID {

			teleported = true
			eventDir = e.Direction

		}
	}
	if teleported == false {
		t.Fatal("diagonal portal crossing did not teleport")
	}
	if math.Abs(float64(human.Yaw-diagonal)) > 1e-3 {
		t.Fatalf("diagonal facing = %v rad, want preserved %v rad", human.Yaw, diagonal)
	}
	wantDir := AimDirection(diagonal, 0)
	if eventDir.Distance(wantDir) > 1e-3 {
		t.Fatalf("teleport event direction = %v, want %v", eventDir, wantDir)
	}

}

func TestLevelExitAndSublevelDoorProduceTransitions(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0, 0.05, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("exit_1", "level_exit", [3]float32{4, 0.05, 0}, 0, levels.ExitProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			TargetLevel: "level2",
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.Position = maths.V3(4, 0.05, 0)
	s.Step(1.0 / 120.0)
	tr := s.TakeTransition()
	if tr == nil || tr.Level != "level2" || tr.Done {
		t.Fatalf("transition = %+v", tr)
	}
	if s.TakeTransition() != nil {
		t.Fatal("transition was not cleared")
	}

	lvl2 := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0, 0.05, 0}, 0, levels.SpawnProps{Slot: 1}),
		entity("sub_1", "sublevel_door", [3]float32{-4, 0.05, 0}, 0, levels.SublevelDoorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			TargetLevel: "secret", TargetSpawn: "entry", ReturnSpawn: "sub_1",
		}),
	})
	s2, err := NewFromLevel(lvl2, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	h2 := s2.ActorByOwner(0)
	h2.Position = maths.V3(-4, 0.05, 0)
	s2.Step(1.0 / 120.0)
	tr2 := s2.TakeTransition()
	if tr2 == nil || tr2.Level != "secret" || tr2.Spawn != "entry" || tr2.Return != "sub_1" {
		t.Fatalf("sublevel transition = %+v", tr2)
	}

}
