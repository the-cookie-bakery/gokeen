package session

import "gokeen/levels"
import "testing"

func TestVorticonSpawnsAndShootsKeen(t *testing.T) {

	world := flatWorld()
	spawn := mathsV3(0, 0.05, 0)
	markers := []SpawnMarker{
		{Kind: KindKeen, Position: spawn},
		{Kind: KindVorticon, Position: mathsV3(0, 0.05, -9)},
	}
	s, err := New(Config{
		Players:       []PlayerConfig{{Name: "Bait"}},
		VorticonCount: 1,
	}, world, levels.Rules{PogoAllowed: false}, spawn, markers)
	if err != nil {
		t.Fatal(err)
	}
	human := s.ActorByOwner(0)
	human.SpawnProtection = 0
	var vort *Actor
	for _, a := range s.Actors() {
		if a.Kind == KindVorticon {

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
