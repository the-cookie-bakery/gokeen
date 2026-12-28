package arena

import "gokeen/assets"
import gameharness "gokeen/game/harness"
import "gokeen/game/harness/elderagent"
import "gokeen/game/harness/sessionadapter"
import "gokeen/game/session"
import "gokeen/harness"
import "gokeen/levels"
import "fmt"

// setupElderRuntime wires autonomous collectible conjuring for authored
// neutral Elders in local/playtest sessions. The dedicated test level also
// receives the deterministic test brain that plans a bridge, conjures an item,
// and creates a decorative entity through the same public harness tools.
func setupElderRuntime(store *assets.Store, resolver levels.AssetResolver, registry *levels.Registry, sim *session.Session, level *levels.Level, is_networked bool) (*elderRuntime, error) {

	if ((store != nil && sim != nil) && level != nil) && (is_networked) == false {

		has_elder := false
		for _, actor := range sim.Actors() {
			if actor != nil && actor.Kind == session.KindVorticonElder {

				has_elder = true
				break

			}
		}
		if has_elder == true {

			adapter, err := sessionadapter.New(sessionadapter.Config{
				Session: sim, Store: store, Base: level,
				Resolver: resolver, Registry: registry,
				Principal: "elder",
				AuthorityProvider: func(harness.PrincipalID) gameharness.Authority {

					for _, actor := range sim.Actors() {
						if actor != nil && actor.Alive && actor.Kind == session.KindVorticonElder {
							return gameharness.Authority{
								Region: &gameharness.Box{
									Min: [3]float32{actor.Position.X - 8, actor.Position.Y - 4, actor.Position.Z - 8},
									Max: [3]float32{actor.Position.X + 8, actor.Position.Y + 8, actor.Position.Z + 8},
								},
								Budget: gameharness.Budget{MaxOwned: 320, MaxTiles: 220, MaxItems: 8, MaxEntities: 8},
							}
						}
					}
					return gameharness.Authority{}

				},
				Policy: harness.Policy{
					Name:            "elder-runtime",
					AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolInspectEntity, gameharness.ToolFindPath},
					AllowWriteKinds: []string{gameharness.OpPlaceTile, gameharness.OpCreateEntity, gameharness.OpSpawnItem, gameharness.OpRemoveOwned},
					MaxOperations:   16,
				},
				Styles: []string{"arena", "keen1", "shared"},
			})
			if err == nil {

				conjurer := &delayedElderConjurer{adapter: adapter, sim: sim}
				sim.SetElderConjurer(conjurer)
				runtime := &elderRuntime{adapter: adapter, conjurer: conjurer}
				if level.ID == "vorticon_elder_test" {

					initial := elderagent.NewScriptedBrain(elderagent.ScriptedConfig{
						From: levels.Vec3{2, 1, 1}, To: levels.Vec3{10, 1, 1},
						Item: "pizza", EntityPosition: levels.Vec3{4, 1, -3},
						ShowcaseKind: "yorp", ShowcaseState: "idle", MaxPlacements: 16,
					})
					expansion := elderagent.NewExpansionBrain(elderagent.ExpansionConfig{Seed: 1, Interval: 5.0})
					brain := elderagent.NewChainBrain(initial, expansion)
					agent, agent_err := elderagent.New(adapter.Service(), harness.Principal{ID: "elder", Active: true}, sim, brain)
					if agent_err == nil {
						runtime.agent = agent
					} else {
						return nil, fmt.Errorf("arena.SetupElderRuntime: %w", agent_err)
					}

				}
				return runtime, nil

			} else {
				return nil, fmt.Errorf("arena.SetupElderRuntime: %w", err)
			}

		} else {
			return nil, nil
		}

	} else {
		return nil, nil
	}

}
