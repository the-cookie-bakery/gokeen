package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/levels"
import "testing"

func TestSession_ArenaTeamsDamage(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "team_test",
		Name:          "Team Test",
		Style:         "arena",
		Mode:          levels.ModeArena,
		Rules:         &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn_a", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: []byte(`{"slot":1}`)},
			{ID: "spawn_b", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, -6}}, Properties: []byte(`{"slot":2}`)},
		},
	}
	sim, err := NewFromLevel(level, physics.NewMesh(nil), Config{Players: []PlayerConfig{
		{Name: "Keen", Team: TeamKeen},
		{Name: "Alien", Team: TeamAlien},
	}})
	if err != nil {
		t.Fatal(err)
	}
	attacker := sim.ActorByOwner(0)
	target := sim.ActorByOwner(1)
	attacker.Position = maths.V3(0, 0, 0)
	target.Position = maths.V3(0, 0, -6)
	attacker.SpawnProtection = 0
	target.SpawnProtection = 0
	sim.SetCommand(0, Command{Yaw: 0, Fire: true})
	sim.Step(1.0 / 120.0)
	if target.Health >= target.MaxHealth {
		t.Fatalf("team-alien player was not damaged by team-keen fire: %d/%d", target.Health, target.MaxHealth)
	}
	if attacker.Health != attacker.MaxHealth {
		t.Fatalf("attacker should be unharmed: %d/%d", attacker.Health, attacker.MaxHealth)
	}

}

func TestSession_NonArenaRejectsAlienTeam(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "coop_team_test",
		Name:          "Coop Team Test",
		Style:         "arena",
		Mode:          levels.ModeCoop,
		Rules:         &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn_a", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}, Properties: []byte(`{"slot":1}`)},
		},
	}
	if _, err := NewFromLevel(level, physics.NewMesh(nil), Config{Players: []PlayerConfig{
		{Name: "Alien", Team: TeamAlien},
	}}); err == nil {
		t.Fatal("alien team should only be allowed in arena mode")
	}

}
