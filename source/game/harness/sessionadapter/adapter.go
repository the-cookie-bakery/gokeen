// Package sessionadapter connects the reusable world harness to a live
// authoritative session. Authored level data stays immutable inside the
// harness World; committed effective levels are installed into the session so
// overlay pickups, props, and tiles use the ordinary simulation systems.
package sessionadapter

import (
	"fmt"
	"math"
	"strconv"

	"gokeen/assets"
	"gokeen/game/harness"
	"gokeen/game/session"
	"gokeen/harness"
	"gokeen/levels"
)

// Config configures the live adapter. Base is the authored level the harness
// protects; when nil, the session's current level is used.
type Config struct {
	Session           *session.Session
	Store             *assets.Store
	Resolver          levels.AssetResolver
	Registry          *levels.Registry
	Base              *levels.Level
	Principal         harness.PrincipalID
	Authority         gameharness.Authority
	AuthorityProvider func(harness.PrincipalID) gameharness.Authority
	Policy            harness.Policy
	Styles            []string
}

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
	if config.Session == nil {
		return nil, fmt.Errorf("sessionadapter.New: nil session")
	}
	if config.Store == nil {
		return nil, fmt.Errorf("sessionadapter.New: nil asset store")
	}
	if config.Registry == nil {
		config.Registry = levels.BuiltinRegistry()
	}
	base := config.Base
	if base == nil {
		base = config.Session.LevelWorld().Level
	}
	if base == nil {
		return nil, fmt.Errorf("sessionadapter.New: session has no level")
	}
	sim := config.Session
	store := config.Store
	resolver := config.Resolver
	registry := config.Registry
	world, err := gameharness.New(gameharness.Config{
		Base: base,
		Authority: func(principal harness.PrincipalID) gameharness.Authority {
			if config.AuthorityProvider != nil {
				return config.AuthorityProvider(principal)
			}
			return config.Authority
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
	if err != nil {
		return nil, err
	}
	service, err := harness.NewService(world)
	if err != nil {
		return nil, err
	}
	if config.Principal != "" {
		service.Grant(harness.Principal{ID: config.Principal, Active: true}, config.Policy)
	}
	return &Adapter{session: config.Session, world: world, service: service, base: base, principal: config.Principal}, nil
}

// World exposes the harness backend for queries and administrative reset.
func (a *Adapter) World() *gameharness.World { return a.world }

// Service exposes the policy and transaction boundary.
func (a *Adapter) Service() *harness.Service { return a.service }

// Reset restores the authored effective level and drops every overlay object.
func (a *Adapter) Reset() error { return a.world.Reset() }

// Session returns the live simulation owned by this adapter.
func (a *Adapter) Session() *session.Session { return a.session }

func liveActors(sim *session.Session) []gameharness.ActorView {
	actors := sim.Actors()
	out := make([]gameharness.ActorView, 0, len(actors))
	for _, actor := range actors {
		if actor == nil || actor.Alive == false {
			continue
		}
		profile := actor.Profile()
		position := levels.Vec3{float32(actor.Position.X), float32(actor.Position.Y), float32(actor.Position.Z)}
		height := profile.Height
		if math.IsNaN(float64(height)) || height <= 0 {
			height = 1.6
		}
		out = append(out, gameharness.ActorView{
			ID: strconv.FormatUint(uint64(actor.ID), 10), Position: position, Radius: profile.Radius, Height: height,
		})
	}
	return out
}
