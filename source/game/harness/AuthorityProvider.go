package gameharness

import "gokeen/harness"

// AuthorityProvider resolves current live authority for a principal. It lets an
// adapter keep an NPC's permitted region around the moving character.
type AuthorityProvider func(harness.PrincipalID) Authority
