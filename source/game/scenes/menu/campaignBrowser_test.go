package menu

import "gokeen/game/campaign"
import gameui "gokeen/game/presentation/ui"
import "testing"

func TestCampaignNavigation(t *testing.T) {

	t.Setenv("GOKEEN_CAMPAIGN_PATH", t.TempDir()+"/save.json")
	host := &menuSmokeHost{}
	st := newMenuState()
	s := menuSession{host: host, state: st}
	key := func(code int) menuAction {
		return st.handleInput(gameui.Input{Keys: []int{code}}, 1000, 750, host)
	}
	if _, err := s.handleAction(key(gameui.KeyEnter), 1000, 750); err != nil || st.screen != screenCampaign {
		t.Fatal("campaign mode not reachable from title")
	}
	c := &st.courses
	if len(c.preview.Vertices) == 0 {
		t.Fatal("missing campaign preview")
	}
	key(gameui.KeyEnter)
	title, rows := c.rows()
	if title != "KEEN 1: MAROONED ON MARS" || rows[0] != "NEW GAME" {
		t.Fatalf("unexpected campaign: %q %v", title, rows)
	}
	if key(gameui.KeyEnter) != actCourse || c.state.Snapshot().LevelID != "level01" {
		t.Fatal("new game should start at level01")
	}
	c.state.CompleteLevel("level01", "level02")
	if err := c.state.Save(); err != nil {
		t.Fatal(err)
	}
	c.open(host)
	key(gameui.KeyEnter)
	_, rows = c.rows()
	if rows[0] != "CONTINUE" || c.unlocked(1) == false || c.unlocked(2) {
		t.Fatalf("invalid saved unlocks: %+v", c.state.Snapshot())
	}
	key(gameui.KeyDown)
	key(gameui.KeyEnter)
	if c.page != confirmPage {
		t.Fatal("missing overwrite confirmation")
	}
	key(gameui.KeyEscape)
	if key(gameui.KeyEnter) != actCourse || campaign.LoadState().Snapshot().LevelID != "level02" {
		t.Fatal("cancel lost saved progress")
	}

}
