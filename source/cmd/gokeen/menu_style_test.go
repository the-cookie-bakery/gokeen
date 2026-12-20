package main

import (
	"testing"

	"gokeen/assets"
	"gokeen/levels"
)

func TestAvailableLevelStylesOrder(t *testing.T) {
	pack := assets.NewPack()
	pack.Styles["shared"] = assets.Style{FormatVersion: assets.StyleFormatVersion, ID: "shared", Name: "Shared", Series: "gokeen"}
	pack.Styles["arena"] = assets.Style{FormatVersion: assets.StyleFormatVersion, ID: "arena", Name: "Practice Arena", Series: "gokeen", FallbackStyle: "shared"}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	styles := availableLevelStyles(&gameRuntime{store: store})
	if len(styles) != 1 || styles[0].ID != "arena" {
		t.Fatalf("styles = %+v, want only arena", styles)
	}
	seenShared := false
	for _, s := range styles {
		if s.ID == "shared" {
			seenShared = true
		}
	}
	if seenShared {
		t.Fatal("shared style should not be offered for new levels")
	}
}

func TestBlankLevelForStyle(t *testing.T) {
	lvl := blankLevelForStyle("tutorial_01", "Tutorial 01", "arena")
	if lvl.Style != "arena" || lvl.ID != "tutorial_01" || lvl.Name != "Tutorial 01" {
		t.Fatalf("blank level header = %+v", lvl)
	}
	if len(lvl.Geometry) != 0 || len(lvl.Tiles) != 0 || len(lvl.Entities) != 1 {
		t.Fatalf("blank level should not copy geometry: geom=%d tiles=%d entities=%d", len(lvl.Geometry), len(lvl.Tiles), len(lvl.Entities))
	}
	if lvl.Entities[0].Type != "keen_spawn" {
		t.Fatalf("blank level entity = %+v", lvl.Entities[0])
	}
	if lvl.Rules == nil || lvl.Rules.Runtime != levels.RuntimeSession {
		t.Fatalf("blank level rules = %+v", lvl.Rules)
	}
}
