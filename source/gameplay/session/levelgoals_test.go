package session

import (
	"encoding/json"
	"math"
	"testing"

	maths "gokeen/engine/mathematics"
	"gokeen/levels"
)

func testLevel(entities []levels.EntitySpec) *levels.Level {
	return &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "test",
		Name:          "Test",
		Environment:   levels.Environment{Ambient: levels.RGB{}},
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
	if !sawCheckpoint || s.CheckpointID(human.ID) != "cp_1" {
		t.Fatalf("checkpoint not activated: event=%v id=%q", sawCheckpoint, s.CheckpointID(human.ID))
	}
	human.Position = maths.V3(12, 0.05, 0)
	human.Alive = false
	human.RespawnTimer = 0.001
	s.Step(1.0 / 120.0)
	if !human.Alive {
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
		}),
		entity("door_b", "transport_door", [3]float32{4, 0.05, 0}, 180, levels.TransportDoorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:        "door_a", Cooldown: 0.05,
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.Position = maths.V3(-4, 0.05, 0)
	sawTeleport := false
	for _, ev := range s.Step(1.0 / 120.0) {
		if ev.Type == EventTeleport && ev.Actor == human.ID {
			sawTeleport = true
		}
	}
	if !sawTeleport {
		t.Fatal("no teleport event")
	}
	if math.Abs(float64(human.Position.X-4)) > 0.01 || math.Abs(float64(human.Position.Z)) > 0.01 {
		t.Fatalf("teleport destination = %v", human.Position)
	}
	// Keeping the actor on the arrival door must not bounce them straight back.
	s.Step(1.0 / 120.0)
	if math.Abs(float64(human.Position.X-4)) > 0.01 || math.Abs(float64(human.Position.Z)) > 0.01 {
		t.Fatalf("actor bounced back immediately: %v", human.Position)
	}
	// Leave the arrival door and wait out the cooldown, then re-enter it.
	human.Position = maths.V3(0, 0.05, 0)
	for i := 0; i < 12; i++ {
		human.Position = maths.V3(0, 0.05, 0)
		s.Step(1.0 / 120.0)
	}
	human.Position = maths.V3(4, 0.05, 0)
	s.Step(1.0 / 120.0)
	if math.Abs(float64(human.Position.X+4)) > 0.01 || math.Abs(float64(human.Position.Z)) > 0.01 {
		t.Fatalf("return teleport failed: %v", human.Position)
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
