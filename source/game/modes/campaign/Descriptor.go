package campaign

import "gokeen/game/modes"

// Descriptor returns the single-player campaign mode descriptor.
func Descriptor() modes.Descriptor {
	return modes.Descriptor{
		ID:                 "campaign",
		DisplayName:        "Campaign",
		Multiplayer:        false,
		MinPlayers:         1,
		MaxPlayers:         1,
		AllowsAlienSpawns:  true,
		DefaultView:        "third_person",
		SupportsViewToggle: true,
	}
}
