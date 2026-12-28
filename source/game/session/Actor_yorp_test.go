package session

import "gokeen/engine/physics"
import "gokeen/levels"
import "testing"

func TestYorpLeapsLandsAndAttacks(t *testing.T) {

	spawn := mathsV3(0, .05, 0)
	s, err := New(Config{Players: []PlayerConfig{{Name: "Keen"}}, YorpCount: 1},
		flatWorld(), levels.Rules{}, spawn, []SpawnMarker{
			{Kind: KindKeen, Position: spawn},
			{Kind: KindYorp, Position: mathsV3(0, .05, -4.7)},
		})
	if err != nil {
		t.Fatal(err)
	}
	player := s.ActorByOwner(0)
	player.SpawnProtection = 0
	var yorp *Actor
	for _, actor := range s.Actors() {
		if actor.Kind == KindYorp {
			yorp = actor
		}
	}
	if yorp == nil {
		t.Fatal("missing Yorp")
	}
	jumped, landed, attacked := false, false, false
	for i := 0; i < 240; i++ {

		for _, ev := range s.Step(1.0 / 120) {
			if ev.Type == EventYorpAttack && ev.Actor == yorp.ID && ev.Target == player.ID {
				attacked = true
			}
		}
		jumped = jumped || (yorp.Grounded == false && yorp.Velocity.Y > 1)
		landed = landed || (jumped && yorp.Grounded)

	}
	if landed == false || attacked == false || player.Health >= player.MaxHealth {
		t.Fatalf("jumped=%v landed=%v attacked=%v health=%d", jumped, landed, attacked, player.Health)
	}

}

func TestMartianAlertRequiresRangeAndClearSight(t *testing.T) {

	wall := boxTriangles(mathsV3(-2, 0, 3), mathsV3(2, 4, 4))
	space := physics.NewMesh(wall)
	keen := &Actor{Kind: KindKeen, Team: TeamKeen, Alive: true}
	for _, kind := range []ActorKind{KindYorp, KindGarg} {

		bot := &Actor{Kind: kind, Team: TeamAlien, Alive: true}
		keen.Position = mathsV3(0, 0, 7)
		if bot.CanSee(keen, nil) == false || bot.CanSee(keen, space) == true {
			t.Fatalf("%s should notice Keen behind it only without the wall", kind)
		}
		keen.Position.Z = 25
		if bot.CanSee(keen, nil) == true {
			t.Fatalf("%s noticed distant Keen", kind)
		}

	}

}
