package arena

import "gokeen/levels"
import "testing"

func TestUnsupportedNetworkedElder(t *testing.T) {

	level := &levels.Level{Entities: []levels.EntitySpec{{ID: "elder", Type: "vorticon_elder_spawn"}}}
	if unsupportedNetworkedElder(level) == false {
		t.Fatal("elder marker was not rejected for networked sessions")
	}
	level.Entities[0].Type = "vorticon_guard_spawn"
	if unsupportedNetworkedElder(level) == true {
		t.Fatal("hostile Vorticon marker was incorrectly gated")
	}
	if unsupportedNetworkedElder(nil) == true {
		t.Fatal("nil level was gated")
	}

}
