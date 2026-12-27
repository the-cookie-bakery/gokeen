package session

import maths "gokeen/engine/mathematics"
import "gokeen/levels"
import "testing"

func TestThirdPersonAimConvergesOnCrosshair(t *testing.T) {

	world := flatWorld()
	markers := []SpawnMarker{{Kind: KindKeen, Position: maths.V3(0, 0.05, 0)}}
	s, err := New(Config{Players: []PlayerConfig{{Name: "Aim", Team: TeamKeen}}}, world, levels.Rules{PogoAllowed: false}, maths.V3(0, 0.05, 0), markers)
	if err != nil {
		t.Fatal(err)
	}
	player := s.ActorByOwner(0)
	target := s.spawnActor(KindYorp, TeamAlien, -1, "Target", maths.V3(2.4, 0.05, -8), true)
	target.SpawnProtection = 0
	player.SpawnProtection = 0
	cam_origin := maths.V3(1.0, 2.6, 6.0)
	to_target := target.Center().Sub(cam_origin)
	cmd := Command{
		Yaw: 0, Pitch: 0, Fire: true,
		HasAimRay: true, AimOrigin: cam_origin, AimDirection: to_target.Normalize(),
	}
	hit := false
	for i := 0; i < 4 && hit == false; i++ {

		s.SetCommand(0, cmd)
		for _, ev := range s.Step(1.0 / 120.0) {

			if ev.Type == EventHit && ev.Target == target.ID {

				hit = true

			}

		}

	}
	if hit == false {
		t.Fatalf("third-person crosshair aim did not hit offset target (health=%d)", target.Health)
	}

}
