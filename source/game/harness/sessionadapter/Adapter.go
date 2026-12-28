package sessionadapter

import maths "gokeen/engine/mathematics"
import gameharness "gokeen/game/harness"
import "gokeen/game/session"
import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "fmt"

// Adapter owns the harness world and service for one live session.
type Adapter struct {
	session   *session.Session
	world     *gameharness.World
	service   *harness.Service
	base      *levels.Level
	principal harness.PrincipalID
}

// New constructs a live adapter. The session is not modified until a write
// transaction commits.
func New(config Config) (*Adapter, error) {

	if config.Session != nil {

		if config.Store != nil {

			if config.Registry == nil {
				config.Registry = levels.BuiltinRegistry()
			}
			base := config.Base
			if base == nil {
				base = config.Session.LevelWorld().Level
			}
			if base != nil {

				sim := config.Session
				store := config.Store

				resolver := config.Resolver
				if resolver == nil {
					resolver = levels.StoreResolver{Store: store}
				}
				registry := config.Registry
				world, err := gameharness.New(gameharness.Config{
					Base: base, Resolver: resolver,
					Authority: func(principal harness.PrincipalID) gameharness.Authority {

						if config.AuthorityProvider == nil {
							return config.Authority
						} else {
							return config.AuthorityProvider(principal)
						}

					},
					Occupancy: func() []gameharness.ActorView {
						return liveActors(sim)
					},
					Styles: config.Styles,
					Apply: func(previous, next *levels.Level) error {

						_, err := sim.PatchLevel(store, resolver, registry, next)
						return err

					},
				})
				if err == nil {

					service, err := harness.NewService(world)
					if err == nil {

						if config.Principal != "" {
							service.Grant(harness.Principal{ID: config.Principal, Active: true}, config.Policy)

						}
						return &Adapter{session: config.Session, world: world, service: service, base: base, principal: config.Principal}, nil

					} else {
						return nil, err

					}

				} else {
					return nil, err

				}

			} else {
				return nil, fmt.Errorf("sessionadapter.New: Session has no level")

			}

		} else {
			return nil, fmt.Errorf("sessionadapter.New: Nil asset store")

		}
	} else {
		return nil, fmt.Errorf("sessionadapter.New: Nil session")
	}

}

// ConjureElderItem implements session.ElderConjurer by submitting an ordinary
// spawn_item transaction through the adapter's policy and ownership boundary.
// It holds no privileged path to the session or overlay.
func (a *Adapter) ConjureElderItem(owner session.ActorID, item string, position maths.Vec3) bool {

	if a.principal != "" {

		revision := a.service.Revision()
		position_value := levelsVec(position)
		args, err := json.Marshal(map[string]any{
			"expected_revision": revision,
			"operations": []map[string]any{{
				"id": fmt.Sprintf("conjure-%d-%d-%s", owner, revision, item), "kind": gameharness.OpSpawnItem,
				"payload": map[string]any{"item": item, "position": position_value},
			}},
		})

		if err == nil {

			result := a.service.Invoke(harness.Principal{ID: a.principal, Active: true}, harness.Call{
				Tool: gameharness.ToolSpawnItems, Args: args,
				IdempotencyKey: fmt.Sprintf("conjure-%d-%d", owner, revision),
			})

			return result.OK

		} else {
			return false

		}

	} else {
		return false
	}

}

// World exposes the harness backend for queries and administrative reset.
func (a *Adapter) World() *gameharness.World { return a.world }

// Service exposes the policy and transaction boundary.
func (a *Adapter) Service() *harness.Service { return a.service }

// Reset restores the authored effective level and drops every overlay object.
func (a *Adapter) Reset() error { return a.world.Reset() }

// Session returns the live simulation owned by this adapter.
func (a *Adapter) Session() *session.Session { return a.session }
