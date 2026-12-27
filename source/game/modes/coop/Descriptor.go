package coop

import "gokeen/game/modes"

// Descriptor returns the cooperative mode descriptor.
func Descriptor() modes.Descriptor {
	return modes.Descriptor{
		ID:                 "coop",
		DisplayName:        "Co-op",
		Multiplayer:        true,
		MinPlayers:         1,
		MaxPlayers:         8,
		AllowsAlienSpawns:  true,
		DefaultView:        "first_person",
		SupportsViewToggle: true,
	}
}
