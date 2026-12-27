package arena

import "gokeen/game/modes"

// Descriptor returns the arena mode descriptor.
func Descriptor() modes.Descriptor {
	return modes.Descriptor{
		ID:                 "arena",
		DisplayName:        "Arena",
		Multiplayer:        true,
		MinPlayers:         1,
		MaxPlayers:         8,
		AllowsAlienSpawns:  true,
		DefaultView:        "first_person",
		SupportsViewToggle: true,
	}
}
