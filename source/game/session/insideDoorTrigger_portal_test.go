package session

import maths "gokeen/engine/mathematics"
import "gokeen/game/components"
import "gokeen/levels"
import "math"
import "testing"

func TestPortalApertureIsOneSidedAndForwardFacing(t *testing.T) {

	dest := maths.V3(4, 0, 0)
	d := &components.Door{
		Kind: components.DoorTransport, Position: maths.V3(0, 2, 0),
		Yaw: float32(-math.Pi / 2), Volume: maths.V3(2, 4, 2),
		DestPos: &dest, DestYaw: float32(math.Pi / 2),
	}
	front := maths.V3(-0.2, 0, 0)
	back := maths.V3(0.2, 0, 0)
	facing_in := AimDirection(float32(math.Pi/2), 0)
	facing_away := AimDirection(float32(-math.Pi/2), 0)
	if insideDoorTrigger(front, facing_in, d) == false {
		t.Fatal("front-side entry was rejected")
	}
	if insideDoorTrigger(back, AimDirection(float32(-math.Pi/2), 0), d) == true {
		t.Fatal("backside entry was accepted")
	}
	if insideDoorTrigger(front, facing_away, d) == true {
		t.Fatal("backward movement through the front face was accepted")
	}

}

func TestPortalDoorRejectsBacksideAndBackwardTravel(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{-3, 0.05, 0}, 90, levels.SpawnProps{Slot: 1}),
		entity("door_a", "transport_door", [3]float32{-1, 2, 0}, -90, levels.TransportDoorProps{
			VolumeProps:    levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			TargetPosition: &levels.Vec3{5, 0.05, 0}, TargetRotation: &levels.Euler{0, 90, 0},
		}),
	})
	for _, tc := range []struct {
		name string
		pos  maths.Vec3
		yaw  float32
		fwd  float32
		want bool
	}{
		{"front_forward", maths.V3(-3, 0.05, 0), float32(math.Pi / 2), 1, true},
		{"front_backward", maths.V3(-3, 0.05, 0), float32(-math.Pi / 2), -1, false},
		{"backside_forward", maths.V3(1, 0.05, 0), float32(-math.Pi / 2), 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {

			s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
			if err != nil {
				t.Fatal(err)
			}
			human := s.ActorByOwner(0)
			human.Position = tc.pos
			human.Yaw = tc.yaw
			teleported := false
			for i := 0; i < 180; i++ {

				s.SetCommand(0, Command{Yaw: tc.yaw, Forward: tc.fwd})
				for _, ev := range s.Step(1.0 / 120.0) {
					if ev.Type == EventTeleport && ev.Actor == human.ID {
						teleported = true
					}
				}

			}
			if teleported != tc.want {
				t.Fatalf("teleported=%v want %v pos=%v", teleported, tc.want, human.Position)
			}

		})
	}

}

func TestPortalShotRejectsBacksideCrossing(t *testing.T) {

	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{2, 0.05, 0}, -90, levels.SpawnProps{Slot: 1}),
		entity("door_a", "transport_door", [3]float32{-1, 2, 0}, -90, levels.TransportDoorProps{
			VolumeProps:    levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			TargetPosition: &levels.Vec3{5, 0.05, 0}, TargetRotation: &levels.Euler{0, 90, 0},
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.Position = maths.V3(2, 0, 0)
	s.SetCommand(0, Command{Yaw: float32(-math.Pi / 2), Fire: true})
	for _, ev := range s.Step(1.0 / 120.0) {
		if ev.Type == EventShotBeam && ev.Actor == human.ID {
			t.Fatal("backside shot crossed the portal")
		}
	}

}

func TestPortalExitOnlyDestinationCannotBeEntered(t *testing.T) {

	exit := levels.Vec3{4, 0.05, 0}
	lvl := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{-3, 0.05, 0}, 90, levels.SpawnProps{Slot: 1}),
		entity("door_a", "transport_door", [3]float32{-1, 2, 0}, -90, levels.TransportDoorProps{
			VolumeProps: levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			Link:        "door_b",
		}),
		entity("door_b", "transport_door", [3]float32{1, 2, 0}, 90, levels.TransportDoorProps{
			VolumeProps:  levels.VolumeProps{Size: &levels.Vec3{2, 4, 2}},
			ExitPosition: &exit, ExitRotation: &levels.Euler{0, 90, 0},
		}),
	})
	s, err := NewFromLevel(lvl, flatWorld(), Config{Players: []PlayerConfig{{Name: "P1"}}})
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.Position = maths.V3(3, 0, 0)
	s.SetCommand(0, Command{Yaw: float32(math.Pi / 2), Forward: 1})
	for i := 0; i < 120; i++ {
		for _, ev := range s.Step(1.0 / 120.0) {
			if ev.Type == EventTeleport && ev.Actor == human.ID {
				t.Fatal("exit-only destination teleported the actor backwards")
			}
		}
	}
	found := false
	for _, d := range s.Doors() {
		if d.ID == "door_b" && d.Transport && d.DestPos == nil {
			found = true
		}
	}
	if found == false {
		t.Fatal("exit-only portal view was not exported for shimmer rendering")
	}

}
