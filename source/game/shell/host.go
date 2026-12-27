package shell

import arenaScene "gokeen/game/scenes/arena"

var _ arenaScene.Host = (*gameRuntime)(nil)

// Shared service accessors.

// Scene entry points used by the menu host.
