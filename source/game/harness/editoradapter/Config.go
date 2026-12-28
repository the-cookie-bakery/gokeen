package editoradapter

import gameharness "gokeen/game/harness"
import "gokeen/harness"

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
