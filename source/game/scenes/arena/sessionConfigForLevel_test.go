package arena

import "gokeen/assets"
import "gokeen/game/netplay"
import "gokeen/game/session"
import "gokeen/levels"
import "net"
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
		random    int
	}{
		{"arena", 8, 2, 0, 2},
		{"arena_duel_test", 1, 0, 0, 0},
		{"campaign_test", 0, 0, 0, 0},
		{"coop_test", 0, 0, 0, 0},
		{"elevator_test", 0, 0, 0, 0},
		{"portal_test", 0, 0, 0, 0},
		{"keycard_test", 0, 0, 0, 0},
		{"showcase_test", 0, 0, 0, 0},
	}
	players := []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}
	for _, tc := range cases {

		t.Run(tc.id, func(t *testing.T) {

			level, err := levels.LoadEmbedded(levels.LevelID(tc.id), resolver, registry)
			if err != nil {

				t.Fatal(err)

			}
			cfg := sessionConfigForLevel(level, players, nil, "", 8, 2)
			if cfg.YorpCount != tc.yorps || cfg.GargCount != tc.gargs || cfg.VorticonCount != tc.vorticons || cfg.RandomVorticonCount != tc.random {
				t.Fatalf("bot cfg = %d/%d/%d random=%d, want %d/%d/%d random=%d", cfg.YorpCount, cfg.GargCount, cfg.VorticonCount, cfg.RandomVorticonCount, tc.yorps, tc.gargs, tc.vorticons, tc.random)
			}
			if tc.random > 0 && cfg.Seed == 0 {
				t.Fatal("arena random vorticons need a non-zero seed")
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
				switch {

				case actor.Kind == session.KindYorp:
					yorps++

				case actor.Kind == session.KindGarg:
					gargs++

				case actor.Kind.IsVorticon():
					if actor.Kind < session.KindVorticonGuard || actor.Kind > session.KindVorticonWoman {
						t.Fatalf("invalid Vorticon kind %v", actor.Kind)
					}
					vorticons++

				}
			}
			want_vorticons := tc.vorticons + tc.random
			if yorps != tc.yorps || gargs != tc.gargs || vorticons != want_vorticons {
				t.Fatalf("spawned actors = %d/%d/%d, want %d/%d/%d", yorps, gargs, vorticons, tc.yorps, tc.gargs, want_vorticons)
			}
			if tc.random > 0 {
				for _, actor := range sim.Actors() {
					if actor.Kind.IsVorticon() && actor.Name == "" {
						t.Fatal("random Vorticon missing display name")
					}
				}
			}

		})

	}

}

func TestSessionConfigForLevel_HostedArenaUsesRandomVorticons(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	level, err := levels.LoadEmbedded("arena", levels.StoreResolver{Store: store}, levels.BuiltinRegistry())
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	host, err := netplay.StartHost(netplay.HostOptions{HostName: "Host", Port: port, MaxPlayers: 2, YorpCount: 1, GargCount: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	cfg := sessionConfigForLevel(level, []session.PlayerConfig{{Name: "Host", Team: session.TeamKeen}}, host, "", 8, 2)
	if cfg.YorpCount != 1 || cfg.GargCount != 2 || cfg.RandomVorticonCount != 2 {
		t.Fatalf("hosted arena cfg = yorp:%d garg:%d random-vorticons:%d", cfg.YorpCount, cfg.GargCount, cfg.RandomVorticonCount)
	}

}
