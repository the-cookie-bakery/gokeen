package session

import maths "gokeen/engine/mathematics"
import "gokeen/levels"
import "math"
import "testing"

func TestHitscanTravelsThroughPortalAndHitsBeyond(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{-4, 0.05, 0}, 90, levels.SpawnProps{Slot: 1}),
		entity("garg_1", "garg_spawn", [3]float32{6, 0.05, 0}, 0, levels.EmptyProps{}),
		entity("door_a", "transport_door", [3]float32{-1, 2, 0}, -90, levels.TransportDoorProps{
			VolumeProps:  levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:         "door_b",
			ExitPosition: &levels.Vec3{-3, 0, 0}, ExitRotation: &levels.Euler{0, -90, 0},
		}),
		entity("door_b", "transport_door", [3]float32{1, 2, 0}, 90, levels.TransportDoorProps{
			VolumeProps:  levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:         "door_a",
			ExitPosition: &levels.Vec3{3, 0, 0}, ExitRotation: &levels.Euler{0, 90, 0},
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{
		Players: []PlayerConfig{{Name: "P1"}}, GargCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	var target *Actor
	for _, a := range s.Actors() {
		if a.Kind == KindGarg {
			target = a
		}
	}
	if target == nil {
		t.Fatal("missing portal-shot target")
	}
	human.Position = maths.V3(-4, 0, 0)
	target.Position = maths.V3(6, 0, 0)
	target.SpawnProtection = 0
	target.Health = target.MaxHealth
	s.SetCommand(0, Command{Yaw: float32(math.Pi / 2), Fire: true})
	events := s.Step(1.0 / 120.0)

	var shot, beam *Event
	var hit *Event
	for i := range events {
		switch events[i].Type {

		case EventShot:
			shot = &events[i]

		case EventShotBeam:
			beam = &events[i]

		case EventHit:
			if events[i].Target == target.ID {
				hit = &events[i]
			}

		}
	}
	if shot == nil || beam == nil || hit == nil {
		t.Fatalf("portal shot events missing: %+v", events)
	}
	if math.Abs(float64(shot.Point.X-(-1))) > 0.05 {
		t.Fatalf("first segment should stop at source aperture, point=%v", shot.Point)
	}
	if beam.Origin.X < 2.95 {
		t.Fatalf("continuation beam should start at exit gateway, origin=%v", beam.Origin)
	}
	if beam.Direction.X < 0.99 {
		t.Fatalf("beam direction was not preserved through the portal: %v", beam.Direction)
	}
	if target.Health >= target.MaxHealth {
		t.Fatalf("target beyond portal was not damaged: health=%d", target.Health)
	}

}

func TestPortalShotPreservesDiagonalDirectionAndExitOffset(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{-4, 0.05, 0}, 80, levels.SpawnProps{Slot: 1}),
		entity("door_a", "transport_door", [3]float32{-1, 2, 0}, -90, levels.TransportDoorProps{
			VolumeProps:  levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:         "door_b",
			ExitPosition: &levels.Vec3{-3, 0, 0}, ExitRotation: &levels.Euler{0, -90, 0},
		}),
		entity("door_b", "transport_door", [3]float32{1, 2, 0}, 90, levels.TransportDoorProps{
			VolumeProps:  levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:         "door_a",
			ExitPosition: &levels.Vec3{3, 0, 0}, ExitRotation: &levels.Euler{0, 90, 0},
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.Position = maths.V3(-4, 0, 0)
	const yaw = float32(math.Pi * 80 / 180)
	s.SetCommand(0, Command{Yaw: yaw, Fire: true})
	events := s.Step(1.0 / 120.0)
	var shot, beam *Event
	for i := range events {

		if events[i].Type == EventShot {
			shot = &events[i]
		}
		if events[i].Type == EventShotBeam {
			beam = &events[i]
		}

	}
	if shot == nil || beam == nil {
		t.Fatalf("diagonal portal shot missing beam: %+v", events)
	}
	want := AimDirection(yaw, 0)
	if beam.Direction.Distance(want) > 1e-3 {
		t.Fatalf("diagonal beam direction=%v want %v", beam.Direction, want)
	}
	// The entry point's lateral offset (negative Z) must map to the exit
	// aperture, not collapse to the exit centre.
	if math.Abs(float64(beam.Origin.Z-shot.Point.Z)) > 0.05 {
		t.Fatalf("portal exit offset not preserved: entry=%v exit=%v", shot.Point, beam.Origin)
	}
	if beam.Origin.X < 2.95 {
		t.Fatalf("beam did not emerge from exit gateway: %v", beam.Origin)
	}

}
