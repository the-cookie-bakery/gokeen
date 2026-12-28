package editoradapter

import gameharness "gokeen/game/harness"
import "gokeen/harness"
import "gokeen/levels"
import "fmt"

// Adapter owns one harness service over an editor document.
type Adapter struct {
	document Document
	world    *gameharness.World
	service  *harness.Service
}

// New constructs an editor-backed service.
func New(config Config) (*Adapter, error) {

	if config.Document != nil {

		if config.Principal == "" {
			config.Principal = "editor"
		}
		base := config.Document.HarnessBase()
		if base != nil {

			document := config.Document
			world, err := gameharness.New(gameharness.Config{
				Base: base, Authority: func(harness.PrincipalID) gameharness.Authority { return config.Authority },
				Styles: config.Styles, TileKinds: config.TileKinds, Items: config.Items,
				Resolver: config.Resolver,
				Apply: func(previous, next *levels.Level) error {
					return document.CommitHarness(previous, next)
				},
			})
			if err == nil {

				service, err := harness.NewService(world)
				if err == nil {

					service.Grant(harness.Principal{ID: config.Principal, Active: true}, config.Policy)
					return &Adapter{document: document, world: world, service: service}, nil

				} else {
					return nil, err
				}

			} else {
				return nil, err
			}

		} else {
			return nil, fmt.Errorf("editoradapter.New: Document has no level")
		}

	} else {
		return nil, fmt.Errorf("editoradapter.New: Nil document")
	}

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
