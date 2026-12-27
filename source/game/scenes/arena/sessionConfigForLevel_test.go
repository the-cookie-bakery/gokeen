package arena

import "gokeen/assets"
import "gokeen/game/session"
import "gokeen/levels"
import "testing"

func TestSessionConfigForLevel_AuthoredBotCounts(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {

		t.Fatal(err)

	}
	store, err := assets.NewStore(pack)
	if err != nil {

		t.Fatal(err)

	}
	resolver := levels.StoreResolver{Store: store}
	registry := levels.BuiltinRegistry()
	cases := []struct {
		id        string
		yorps     int
		gargs     int
		vorticons int
	}{
		{"arena", 8, 2, 3},
		{"arena_duel_test", 1, 0, 0},
		{"campaign_test", 0, 0, 0},
		{"coop_test", 0, 0, 0},
		{"elevator_test", 0, 0, 0},
		{"portal_test", 0, 0, 0},
		{"keycard_test", 0, 0, 0},
		{"showcase_test", 0, 0, 0},
	}
	players := []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}
	for _, tc := range cases {

		t.Run(tc.id, func(t *testing.T) {

			level, err := levels.LoadEmbedded(levels.LevelID(tc.id), resolver, registry)
			if err != nil {

				t.Fatal(err)

			}
			cfg := sessionConfigForLevel(level, players, nil, "", 8, 2, 3)
			if cfg.YorpCount != tc.yorps || cfg.GargCount != tc.gargs || cfg.VorticonCount != tc.vorticons {

				t.Fatalf("bot cfg = %d/%d/%d, want %d/%d/%d", cfg.YorpCount, cfg.GargCount, cfg.VorticonCount, tc.yorps, tc.gargs, tc.vorticons)

			}
			world, err := session.WorldFromLevel(store, level)
			if err != nil {

				t.Fatal(err)

			}
			sim, err := session.NewFromLevel(level, world, cfg)
			if err != nil {

				t.Fatal(err)

			}
			var yorps, gargs, vorticons int
			for _, actor := range sim.Actors() {

				switch actor.Kind {

				case session.KindYorp:
					yorps++

				case session.KindGarg:
					gargs++

				case session.KindVorticon:
					vorticons++

				}

			}
			if yorps != tc.yorps || gargs != tc.gargs || vorticons != tc.vorticons {

				t.Fatalf("spawned actors = %d/%d/%d, want %d/%d/%d", yorps, gargs, vorticons, tc.yorps, tc.gargs, tc.vorticons)

			}

		})

	}

}
