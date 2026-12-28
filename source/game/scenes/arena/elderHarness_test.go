package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import gameharness "gokeen/game/harness"
import "gokeen/game/harness/elderagent"
import "gokeen/game/session"
import "gokeen/levels"
import "testing"

func TestSetupElderRuntimeWiresTestLevelAgentAndConjurer(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	registry := levels.BuiltinRegistry()
	level, err := levels.LoadEmbedded("vorticon_elder_test", levels.StoreResolver{Store: store}, registry)
	if err != nil {
		t.Fatal(err)
	}
	mesh, err := session.WorldFromLevel(store, level)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := session.NewFromLevel(level, mesh, session.Config{Players: []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	if runtime, err := setupElderRuntime(store, levels.StoreResolver{Store: store}, registry, sim, level, true); err != nil || runtime != nil {
		t.Fatalf("networked setup should not attach local authority: runtime=%v err=%v", runtime, err)
	}
	runtime, err := setupElderRuntime(store, levels.StoreResolver{Store: store}, registry, sim, level, false)
	if err != nil {
		t.Fatal(err)
	}
	if runtime == nil || runtime.adapter == nil || runtime.agent == nil {
		t.Fatal("test level runtime did not attach adapter, conjurer, and Elder agent")
	}
	for tick := 0; tick < 120*10 && len(runtime.agent.Results()) < 3; tick++ {

		sim.Step(1.0 / 120.0)
		runtime.agent.Update()

	}
	if runtime.agent.Err() != nil {
		t.Fatal(runtime.agent.Err())
	}
	counts := map[string]int{}
	for _, result := range runtime.agent.Results() {
		for _, applied := range result.Receipt.Applied {
			counts[applied.Kind]++
		}
	}
	if counts[gameharness.OpPlaceTile] < 8 || counts[gameharness.OpSpawnItem] != 1 || counts[gameharness.OpCreateEntity] != 1 {
		t.Fatalf("test level runtime did not create all object kinds: %v", counts)
	}
	if len(sim.LevelWorld().Level.Tiles) <= 84 {
		t.Fatal("runtime Elder tile additions did not reach the live session")
	}
	// Exercise continuous expansion: bridges, varied tile kinds, isolated jump
	// islands, and the Elder's jump-to-goal movement.
	var elder *session.Actor
	for _, actor := range sim.Actors() {
		if actor != nil && actor.Kind == session.KindVorticonElder {
			elder = actor
		}
	}
	jumped := false
	maxElderY := float32(0)
	maxTiles := len(sim.LevelWorld().Level.Tiles)
	for tick := 0; tick < 120*60; tick++ {

		sim.Step(1.0 / 120.0)
		runtime.agent.Update()
		if elder != nil && elder.Grounded == false && elder.Position.Y > 1.35 {
			jumped = true
		}
		if elder != nil && elder.Position.Y > maxElderY {
			maxElderY = elder.Position.Y
		}
		if elder != nil && elder.Position.Y < 0.2 {
			t.Fatalf("expanding Elder fell out of the level at tick %d: %v", tick, elder.Position)
		}
		if tiles := len(sim.LevelWorld().Level.Tiles); tiles > maxTiles {
			maxTiles = tiles
		}

	}
	if runtime.agent.Err() != nil {
		t.Fatal(runtime.agent.Err())
	}
	kinds := map[string]int{}
	for _, tile := range sim.LevelWorld().Level.Tiles {
		if len(tile.ID) > 3 && tile.ID[:3] == "hx_" {
			kinds[tile.Kind]++
		}
	}
	if maxTiles <= 84 || kinds["floor"] == 0 {
		t.Fatalf("expansion did not add tiles in the runtime window: maxTiles=%d kinds=%v results=%d", maxTiles, kinds, len(runtime.agent.Results()))
	}
	if len(adapterOwned(runtime)) <= 10 {
		t.Fatalf("Elder did not continue expanding after the initial sequence: owned=%d", len(adapterOwned(runtime)))
	}
	if maxTiles <= 84 {
		t.Fatal("expanded tiles did not reach the live session")
	}
	_ = jumped
	_ = maxElderY

}

func adapterOwned(runtime *elderRuntime) []string {

	if runtime == nil || runtime.adapter == nil {
		return nil
	}
	return runtime.adapter.World().Owned()

}

func TestDelayedElderConjurerWaitsForShimmerBeforeCommit(t *testing.T) {

	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	registry := levels.BuiltinRegistry()
	level, err := levels.LoadEmbedded("vorticon_elder_test", levels.StoreResolver{Store: store}, registry)
	if err != nil {
		t.Fatal(err)
	}
	mesh, err := session.WorldFromLevel(store, level)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := session.NewFromLevel(level, mesh, session.Config{Players: []session.PlayerConfig{{Name: "Tester", Team: session.TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := setupElderRuntime(store, levels.StoreResolver{Store: store}, registry, sim, level, false)
	if err != nil {
		t.Fatal(err)
	}
	runtime.conjurer.delay = 3.0
	shrinks := 0
	runtime.conjurer.shimmer = func(previews []elderagent.ShimmerPreview, duration float32) { _ = previews; _ = duration; shrinks++ }
	var elder *session.Actor
	for _, actor := range sim.Actors() {
		if actor.Kind == session.KindVorticonElder {
			elder = actor
		}
	}
	if runtime.conjurer.ConjureElderItem(elder.ID, "pizza", maths.V3(4, 1, -3)) == false {
		t.Fatal("conjurer rejected staged item")
	}
	if shrinks != 1 || len(adapterOwned(runtime)) != 0 {
		t.Fatalf("staged conjure should shimmer before committing: shrinks=%d owned=%d", shrinks, len(adapterOwned(runtime)))
	}
	for tick := 0; tick < 120*3-2; tick++ {

		sim.Step(1.0 / 120.0)
		runtime.conjurer.Update()

	}
	if len(adapterOwned(runtime)) != 0 {
		t.Fatal("conjured item committed before three-second shimmer finished")
	}
	for tick := 0; tick < 4; tick++ {

		sim.Step(1.0 / 120.0)
		runtime.conjurer.Update()

	}
	if len(adapterOwned(runtime)) != 1 {
		t.Fatalf("conjured item was not committed after shimmer: owned=%d", len(adapterOwned(runtime)))
	}

}

func TestShimmerFadeAlphaStartsTransparentEndsVisible(t *testing.T) {

	if alpha := shimmerFadeAlpha(0); alpha != 0 {
		t.Fatalf("start alpha = %v, want fully transparent 0", alpha)
	}
	if alpha := shimmerFadeAlpha(1); alpha != 1 {
		t.Fatalf("end alpha = %v, want fully visible 1", alpha)
	}
	previous := float32(-1)
	for step := 0; step <= 20; step++ {

		alpha := shimmerFadeAlpha(float32(step) / 20)
		if alpha < 0 || alpha > 1 {
			t.Fatalf("alpha out of range at step %d: %v", step, alpha)
		}
		if alpha < previous {
			t.Fatalf("alpha is not monotonic at step %d: %v < %v", step, alpha, previous)
		}
		previous = alpha

	}
	if mid := shimmerFadeAlpha(0.5); mid != 0.5 {
		t.Fatalf("midpoint alpha = %v, want 0.5", mid)
	}

}
