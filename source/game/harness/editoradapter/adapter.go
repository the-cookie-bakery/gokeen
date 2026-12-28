// Package editoradapter exposes the world harness against an editor document.
// It uses the same operations, safety rules, queries, and planner as the live
// session adapter, but committed levels flow through the document's undo stack.
package editoradapter

import (
	"fmt"

	"gokeen/game/harness"
	"gokeen/harness"
	"gokeen/levels"
)

// Document is the small editor contract needed by the adapter. HarnessBase
// returns the current working copy. CommitHarness is called only after a fully
// validated transaction and must atomically record undo state and install next.
type Document interface {
	HarnessBase() *levels.Level
	CommitHarness(previous, next *levels.Level) error
}

// Adapter owns one harness service over an editor document.
type Adapter struct {
	document Document
	world    *gameharness.World
	service  *harness.Service
}

// Config configures the editor adapter. A zero budget uses the world defaults.
type Config struct {
	Document  Document
	Principal harness.PrincipalID
	Authority gameharness.Authority
	Policy    harness.Policy
	Styles    []string
	TileKinds []string
	Items     []string
}

// New constructs an editor-backed service.
func New(config Config) (*Adapter, error) {
	if config.Document == nil {
		return nil, fmt.Errorf("editoradapter.New: nil document")
	}
	if config.Principal == "" {
		config.Principal = "editor"
	}
	base := config.Document.HarnessBase()
	if base == nil {
		return nil, fmt.Errorf("editoradapter.New: document has no level")
	}
	document := config.Document
	world, err := gameharness.New(gameharness.Config{
		Base: base, Authority: func(harness.PrincipalID) gameharness.Authority { return config.Authority },
		Styles: config.Styles, TileKinds: config.TileKinds, Items: config.Items,
		Apply: func(previous, next *levels.Level) error {
			return document.CommitHarness(previous, next)
		},
	})
	if err != nil {
		return nil, err
	}
	service, err := harness.NewService(world)
	if err != nil {
		return nil, err
	}
	service.Grant(harness.Principal{ID: config.Principal, Active: true}, config.Policy)
	return &Adapter{document: document, world: world, service: service}, nil
}

// World exposes discovery and revision state.
func (a *Adapter) World() *gameharness.World { return a.world }

// Service exposes the policy and transaction boundary.
func (a *Adapter) Service() *harness.Service { return a.service }

// Refresh adopts the document's current working copy after human editing,
// undo, or redo and clears the harness overlay. Pending model calls should be
// discarded or retried because the revision advances.
func (a *Adapter) Refresh() error {
	return a.world.SyncBase(a.document.HarnessBase())
}
