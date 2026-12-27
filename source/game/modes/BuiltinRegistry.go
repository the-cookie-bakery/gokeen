package modes

import "gokeen/levels"

// BuiltinRegistry returns the standard arena, coop, and campaign descriptors.
func BuiltinRegistry() *Registry {

	registry := NewRegistry()
	_ = registry.Register(Descriptor{
		ID:                 levels.ModeArena,
		DisplayName:        "Arena",
		Multiplayer:        true,
		MinPlayers:         1,
		MaxPlayers:         8,
		AllowsAlienSpawns:  true,
		DefaultView:        levels.ViewFirstPerson,
		SupportsViewToggle: true,
	})
	_ = registry.Register(Descriptor{
		ID:                 levels.ModeCoop,
		DisplayName:        "Co-op",
		Multiplayer:        true,
		MinPlayers:         1,
		MaxPlayers:         8,
		AllowsAlienSpawns:  true,
		SpawnerFromMarkers: true,
		SharedCheckpoints:  true,
		DefaultView:        levels.ViewFirstPerson,
		SupportsViewToggle: true,
	})
	_ = registry.Register(Descriptor{
		ID:                 levels.ModeCampaign,
		DisplayName:        "Campaign",
		Multiplayer:        false,
		MinPlayers:         1,
		MaxPlayers:         1,
		AllowsAlienSpawns:  true,
		SpawnerFromMarkers: true,
		DefaultView:        levels.ViewThirdPerson,
		SupportsViewToggle: true,
	})
	return registry

}
