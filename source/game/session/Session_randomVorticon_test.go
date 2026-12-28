package session

import "gokeen/levels"
import "testing"

func TestArenaSpawnsTwoRandomVorticons(t *testing.T) {

	markers := []SpawnMarker{{Kind: KindKeen, Position: mathsV3(0, 0.05, 0)}}
	for _, kind := range []ActorKind{KindVorticonGuard, KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman} {
		markers = append(markers,
			SpawnMarker{Kind: kind, Position: mathsV3(-6, 0.05, 0)},
			SpawnMarker{Kind: kind, Position: mathsV3(6, 0.05, 0)},
		)
	}
	seen := map[ActorKind]bool{}
	for seed := uint64(1); seed <= 16; seed++ {

		s, err := New(Config{
			Players:             []PlayerConfig{{Name: "Keen"}},
			RandomVorticonCount: 2,
			Seed:                seed,
		}, flatWorld(), levels.Rules{}, mathsV3(0, 0.05, 0), markers)
		if err != nil {
			t.Fatal(err)
		}
		vorticons := 0
		for _, a := range s.Actors() {
			if a.Kind.IsVorticon() == true {

				vorticons++
				seen[a.Kind] = true
				if a.Name == "" {
					t.Fatalf("seed %d: Vorticon %v has no display name", seed, a.Kind)
				}

			}
		}
		if vorticons != 2 {
			t.Fatalf("seed %d: spawned %d Vorticons, want 2", seed, vorticons)
		}

	}
	if len(seen) < 2 {
		t.Fatalf("random selection never varied roles: %v", seen)
	}

}

func TestVorticonSpawnFallsBackToOtherVorticonMarker(t *testing.T) {

	s, err := New(Config{
		Players: []PlayerConfig{{Name: "Keen"}},
	}, flatWorld(), levels.Rules{}, mathsV3(0, 0.05, 0), []SpawnMarker{
		{Kind: KindKeen, Position: mathsV3(0, 0.05, 0)},
		{Kind: KindVorticonGuard, Position: mathsV3(4, 0.05, -4)},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []ActorKind{KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman} {

		marker := s.chooseSpawnMarker(kind, TeamAlien, -1, nil)
		if marker.Position.Sub(mathsV3(4, 0.05, -4)).Length() > 0.01 {
			t.Fatalf("%v fell back to %v instead of the Vorticon marker", kind, marker.Position)
		}

	}

}
