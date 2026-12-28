// Package sessionadapter connects the reusable world harness to a live
// authoritative session. Authored level data stays immutable inside the
// harness World; committed effective levels are installed into the session so
// overlay pickups, props, and tiles use the ordinary simulation systems.
package sessionadapter

import "gokeen/assets"
import gameharness "gokeen/game/harness"
import "gokeen/game/session"
import "gokeen/harness"
import "gokeen/levels"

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
