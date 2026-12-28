package elderagent

import maths "gokeen/engine/mathematics"
import gameharness "gokeen/game/harness"
import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "fmt"
import "testing"

func TestIslandCellsSizesTwoThreeFour(t *testing.T) {
	for _, size := range []int{2, 3, 4} {

		cells := islandCells(6, -3, 4, size)
		if len(cells) != size*size {
			t.Fatalf("size %d generated %d cells, want %d", size, len(cells), size*size)
		}
		present := make(map[[3]int]bool, len(cells))
		for _, cell := range cells {

			present[cell] = true
			if cell[1] != 4 {
				t.Fatalf("size %d changed support height: %v", size, cell)
			}

		}
		for _, required := range [][3]int{{5, 4, -4}, {6, 4, -4}, {5, 4, -3}, {6, 4, -3}} {
			if present[required] == false {
				t.Fatalf("size %d lacks core capsule footprint cell %v", size, required)
			}
		}

	}
}

func TestExpansionDecorationWeightsFavourGroundAndRareWalls(t *testing.T) {

	brain := &ExpansionBrain{seed: 1}
	counts := map[string]int{}
	const samples = 5400
	for counter := 0; counter < samples; counter++ {

		brain.counter = counter
		counts[brain.decorationKind()]++

	}
	ground := counts["floor"] + counts["platform"]
	wallLike := counts["high"] + counts["cover"] + counts["wall"] + counts["tunnel"]
	if ground <= wallLike {
		t.Fatalf("ground tiles should dominate wall variants: ground=%d wall-like=%d counts=%v", ground, wallLike, counts)
	}
	for _, wall := range []string{"high", "cover", "wall", "tunnel"} {

		if counts[wall] == 0 {
			t.Fatalf("wall variant %q never selected: %v", wall, counts)
		}
		if counts[wall] >= counts["floor"] || counts[wall] >= counts["platform"] {
			t.Fatalf("wall variant %q is not rarer than ground tiles: %v", wall, counts)
		}

	}

}

func TestShimmerPreviewsMatchSpawnedDimensions(t *testing.T) {

	operations := []harness.Operation{
		{Kind: gameharness.OpPlaceTile, Payload: []byte(`{"kind":"floor","position":[2,0,3]}`)},
		{Kind: gameharness.OpSpawnItem, Payload: []byte(`{"item":"pizza","position":[4,1,2]}`)},
		{Kind: gameharness.OpCreateEntity, Payload: []byte(`{"type":"showcase","position":[4,1,-3],"kind":"yorp"}`)},
	}
	previews := writeShimmerPreviews(operations)
	if len(previews) != 3 {
		t.Fatalf("previews=%d", len(previews))
	}
	if previews[0].Center != maths.V3(2.5, 0.5, 3.5) || previews[0].Size != maths.V3(1, 1, 1) {
		t.Fatalf("tile preview = %+v", previews[0])
	}
	if previews[1].Center != maths.V3(4, 1.5, 2) || previews[1].Size != maths.V3(1, 1, 1) {
		t.Fatalf("item preview = %+v", previews[1])
	}
	if previews[2].Center != maths.V3(4, 2, -3) || previews[2].Size != maths.V3(1, 2, 1) {
		t.Fatalf("showcase preview = %+v", previews[2])
	}

}

func TestExpansionFromCentredOneByOneTileUsesReachableDistance(t *testing.T) {

	base := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "tiny_tile", Name: "Tiny Tile",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 1, 0}},
		Tiles:       []levels.TileSpec{{ID: "only_tile", Kind: "floor", Position: levels.Vec3{0, 0, 0}}},
	}
	world, err := gameharness.New(gameharness.Config{
		Base: base,
		Authority: func(harness.PrincipalID) gameharness.Authority {
			return gameharness.Authority{
				Region: &gameharness.Box{Min: [3]float32{-20, -10, -20}, Max: [3]float32{20, 20, 20}},
				Budget: gameharness.Budget{MaxOwned: 80, MaxTiles: 64, MaxItems: 4, MaxEntities: 4},
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	service, err := harness.NewService(world)
	if err != nil {
		t.Fatal(err)
	}
	principal := harness.Principal{ID: "elder", Active: true}
	service.Grant(principal, harness.Policy{
		AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolFindPath},
		AllowWriteKinds: []string{gameharness.OpPlaceTile},
		MaxOperations:   32,
	})
	brain := NewExpansionBrain(ExpansionConfig{Seed: 1, Interval: 5})
	origin := maths.V3(0.5, 1, 0.5)
	request, err := brain.Next(service, principal, ActorContext{Position: origin, Grounded: true, Time: 10})
	if err != nil {
		t.Fatalf("brain on a centred 1x1 tile produced no reachable expansion: %v", err)
	}
	if request.Waypoint == nil || len(request.Operations) == 0 {
		t.Fatalf("incomplete island request: %+v", request)
	}
	distance := maths.V3(request.Waypoint.X-origin.X, 0, request.Waypoint.Z-origin.Z).Length()
	if distance < 2.0 || distance > 3.15 {
		t.Fatalf("island target distance %.2f is outside jump range", distance)
	}
	for _, operation := range request.Operations {

		var payload gameharness.TilePayload
		if err := json.Unmarshal(operation.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Position == (levels.Vec3{0, 0, 0}) {
			t.Fatalf("island overwrote the current 1x1 tile: %+v", payload)
		}

	}

}

func TestStairsProposalClearsElderCapsule(t *testing.T) {

	base := &levels.Level{
		FormatVersion: levels.FormatVersion, ID: "stair_start", Name: "Stair Start",
		Style: "arena", Mode: levels.ModeCampaign,
		Environment: levels.Environment{Ambient: levels.RGBColor{0.3, 0.3, 0.3}},
		Rules:       &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Spawn:       levels.Spawn{Position: levels.Vec3{0, 1, 0}},
	}
	for x := 0; x <= 1; x++ {
		for z := 0; z <= 1; z++ {
			base.Tiles = append(base.Tiles, levels.TileSpec{ID: fmt.Sprintf("floor_%d_%d", x, z), Kind: "floor", Position: levels.Vec3{float32(x), 0, float32(z)}})
		}
	}
	world, err := gameharness.New(gameharness.Config{
		Base: base,
		Authority: func(harness.PrincipalID) gameharness.Authority {
			return gameharness.Authority{
				Region: &gameharness.Box{Min: [3]float32{-20, -10, -20}, Max: [3]float32{20, 20, 20}},
				Budget: gameharness.Budget{MaxOwned: 80, MaxTiles: 64, MaxItems: 4, MaxEntities: 4},
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	service, err := harness.NewService(world)
	if err != nil {
		t.Fatal(err)
	}
	principal := harness.Principal{ID: "elder", Active: true}
	service.Grant(principal, harness.Policy{
		AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolFindPath},
		AllowWriteKinds: []string{gameharness.OpPlaceTile},
		MaxOperations:   32,
	})
	brain := NewExpansionBrain(ExpansionConfig{Seed: 1, Interval: 5})
	brain.counter = 2 // stair action
	actor := maths.V3(1, 1, 1)
	request, err := brain.Next(service, principal, ActorContext{Position: actor, Grounded: true, Time: 10})
	if err != nil {
		t.Fatalf("stair action did not produce a proposal: %v", err)
	}
	if len(request.Operations) != 12 || request.Waypoint == nil {
		t.Fatalf("unexpected stair proposal: ops=%d waypoint=%v", len(request.Operations), request.Waypoint)
	}
	const radius, height = float32(0.3), float32(1.6)
	for _, operation := range request.Operations {

		var payload gameharness.TilePayload
		if err := json.Unmarshal(operation.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		c := payload.Position
		overlapX := c[0]+1 > actor.X-radius && c[0] < actor.X+radius
		overlapZ := c[2]+1 > actor.Z-radius && c[2] < actor.Z+radius
		overlapY := c[1]+1 > actor.Y && c[1] < actor.Y+height
		if overlapX && overlapY && overlapZ {
			t.Fatalf("stair tread %v overlaps Elder capsule at %v", c, actor)
		}

	}
	if request.Waypoint.Y != 4 || request.Waypoint.X != actor.X && request.Waypoint.Z != actor.Z {
		t.Fatalf("unexpected stair top waypoint: %v", request.Waypoint)
	}

}
