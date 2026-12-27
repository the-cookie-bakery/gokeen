package modes

import "gokeen/levels"
import "fmt"

// Descriptor describes one level mode's runtime rules and editor metadata.
type Descriptor struct {
	ID                 levels.Mode
	DisplayName        string
	Multiplayer        bool
	MinPlayers         int
	MaxPlayers         int
	AllowsAlienSpawns  bool
	SpawnerFromMarkers bool
	SharedCheckpoints  bool
	DefaultView        levels.ViewMode
	SupportsViewToggle bool
}

// ValidatePlayerCount checks whether player_count is legal for the mode.
func (d Descriptor) ValidatePlayerCount(player_count int) error {

	if player_count < d.MinPlayers {

		return fmt.Errorf("modes.ValidatePlayerCount: %s requires at least %d players", d.ID, d.MinPlayers)
	} else if d.MaxPlayers > 0 && player_count > d.MaxPlayers {

		return fmt.Errorf("modes.ValidatePlayerCount: %s supports at most %d players", d.ID, d.MaxPlayers)
	}

	return nil

}

// DefaultViewMode returns the level's default view, falling back to the mode
// descriptor and finally first person.
func (d Descriptor) DefaultViewMode(level *levels.Level) levels.ViewMode {

	if level != nil && level.View != nil && level.View.Default != "" {

		return level.View.Default
	} else if d.DefaultView != "" {

		return d.DefaultView
	}

	return levels.ViewFirstPerson

}

// AllowsView reports whether the mode descriptor permits a camera perspective.
func (d Descriptor) AllowsView(level *levels.Level, view levels.ViewMode) bool {

	if level != nil && level.View != nil && len(level.View.Allowed) > 0 {

		for _, allowed := range level.View.Allowed {

			if allowed == view {

				return true
			}
		}

		return false

	}

	return levels.ValidViewMode(view)

}
