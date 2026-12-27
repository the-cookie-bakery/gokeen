package modes

import "testing"
import "gokeen/levels"

func TestRegistry_BuiltinModes(t *testing.T) {

	registry := BuiltinRegistry()
	for _, mode := range []levels.Mode{levels.ModeArena, levels.ModeCoop, levels.ModeCampaign} {

		descriptor, ok := registry.Get(mode)
		if ok == false {

			t.Fatalf("missing descriptor for %q", mode)
		}

		if descriptor.SupportsViewToggle == false {

			t.Fatalf("%q should support view toggling", mode)
		}

	}
	campaign, _ := registry.Get(levels.ModeCampaign)
	if err := campaign.ValidatePlayerCount(2); err == nil {

		t.Fatal("campaign must be single-player")
	}

	if err := campaign.ValidatePlayerCount(1); err != nil {

		t.Fatal(err)
	}

	arena, _ := registry.Get(levels.ModeArena)
	if err := arena.ValidatePlayerCount(4); err != nil {

		t.Fatal(err)
	}

	level := &levels.Level{Mode: levels.ModeCoop, View: &levels.ViewSpec{Default: levels.ViewThirdPerson}}
	if arena.DefaultViewMode(level) != levels.ViewThirdPerson {

		t.Fatal("level default view should override mode default")
	}

}

func TestRegistry_ModeGameplayFlags(t *testing.T) {

	registry := BuiltinRegistry()
	coop, _ := registry.Get(levels.ModeCoop)
	if coop.SharedCheckpoints == false || coop.SpawnerFromMarkers == false {

		t.Fatalf("coop flags = %+v", coop)
	}

	arena, _ := registry.Get(levels.ModeArena)
	if arena.SharedCheckpoints == true || arena.SpawnerFromMarkers == true {

		t.Fatalf("arena flags = %+v", arena)
	}

	campaign, _ := registry.Get(levels.ModeCampaign)
	if campaign.SpawnerFromMarkers == false {

		t.Fatalf("campaign flags = %+v", campaign)
	}

}
