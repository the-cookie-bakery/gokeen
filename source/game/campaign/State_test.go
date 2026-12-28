package campaign

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/game/session"
import "gokeen/levels"
import "testing"

func TestCampaignState_SaveLoadAndProgress(t *testing.T) {

	path := t.TempDir() + "/campaign.json"
	t.Setenv("GOKEEN_CAMPAIGN_PATH", path)
	state := &State{Progress: Progress{
		LevelID: "level_a", Order: []string{"level_a", "level_b"}, Health: 60, Ammo: 12,
		Score: 250, Lives: 2, PogoEnabled: true, Keys: session.KeyBlue,
	}, path: path}
	state.CompleteLevel("level_a", "")
	if state.Progress.LevelID != "level_b" || len(state.Progress.CompletedLevels) != 1 {
		t.Fatalf("progress after completion: %+v", state.Progress)
	}
	state.LoseLife()
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	loaded := LoadState()
	if loaded.Progress.Health != 60 || loaded.Progress.Lives != 1 || loaded.Progress.PogoEnabled || loaded.Progress.Score != 250 {
		t.Fatalf("loaded progress = %+v", loaded.Progress)
	}
	loaded.CompleteLevel("level_b", "")
	if loaded.Progress.CampaignComplete == false {
		t.Fatal("expected campaign completion")
	}

}

func TestCampaignState_ApplyCaptureSession(t *testing.T) {

	state := &State{Progress: Progress{
		Health: 55, Ammo: 17, Score: 90, Lives: 2, PogoEnabled: true, Keys: session.KeyBlue,
	}}
	sim, err := session.New(session.Config{Players: []session.PlayerConfig{{Name: "Keen", Team: session.TeamKeen}}}, physics.NewMesh(nil), levels.Rules{PogoAllowed: true}, maths.V3(0, 0, 0), nil)
	if err != nil {
		t.Fatal(err)
	}
	state.ApplyToSession(sim)
	actor := sim.ActorByOwner(0)
	if actor.Health != 55 || actor.Ammo != 17 || actor.PogoEnabled == false || actor.Keys&session.KeyBlue == 0 || sim.Score(session.TeamKeen) != 90 {
		t.Fatalf("session loadout not applied: %+v score=%d", actor, sim.Score(session.TeamKeen))
	}
	actor.Health = 42
	actor.Keys = session.KeyRed
	sim.SetTeamScore(session.TeamKeen, 140)
	state.CaptureFromSession(sim)
	if state.Progress.Health != 42 || state.Progress.Score != 140 || state.Progress.Keys != session.KeyRed {
		t.Fatalf("session capture mismatch: %+v", state.Progress)
	}

}

func TestStealthLoadoutAndGameOver(t *testing.T) {

	path := t.TempDir() + "/campaign.json"
	t.Setenv("GOKEEN_CAMPAIGN_PATH", path)
	state := NewState(Catalog[0].Fresh(), path)
	state.StartLevel("level08")
	sim, err := session.New(session.Config{Players: []session.PlayerConfig{{Name: "Pilot"}}}, physics.NewMesh(nil), levels.Rules{AmmoMode: "disabled"}, maths.Vec3{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	state.ApplyToSession(sim)
	a := sim.ActorByOwner(0)
	if a.Magazine != 0 || a.Ammo != 0 {
		t.Fatal("campaign armed the player in stealth mode")
	}
	a.Alive = false
	sim.Step(1.0 / 120)
	if a.Alive == false || a.Magazine != 0 || a.Ammo != 0 {
		t.Fatal("stealth respawn changed loadout")
	}
	state.CaptureFromSession(sim)
	state.CompleteLevel("level08", "level09")
	if state.Snapshot().Ammo != 50 {
		t.Fatal("stealth consumed campaign ammunition")
	}
	for i := 0; i < 3; i++ {
		state.LoseLife()
	}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	if LoadState().Snapshot().Lives != 0 {
		t.Fatal("game over restored lives")
	}

}
