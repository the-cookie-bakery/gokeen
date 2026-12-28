// Package gameharness implements the game-specific side of the world harness:
// an owned overlay over an immutable authored level, safety validation, scoped
// discovery, and movement-aware path planning.
package gameharness

import "gokeen/levels"

// Operation kinds. The harness service enforces which kinds a principal policy
// permits; this package validates payloads and world safety.
const (
	OpPlaceTile    = "place_tile"
	OpCreateEntity = "create_entity"
	OpSpawnItem    = "spawn_item"
	OpSetStyle     = "set_style"
	OpRemoveOwned  = "remove_owned"
)

const (
	ToolFindEntities   = "find_entities"
	ToolInspectEntity  = "inspect_entity"
	ToolFindPath       = "find_path"
	ToolPlaceTiles     = "place_tiles"
	ToolCreateEntities = "create_entities"
	ToolSpawnItems     = "spawn_items"
	ToolSetStyle       = "set_style"
	ToolRemoveOwned    = "remove_created"
)

// TilePayload describes one added grid cell. Position is the minimum corner of
// the 1 m cell. Unsupported kinds such as hazards and lights are rejected.
type TilePayload struct {
	Kind     string       `json:"kind"`
	Variant  string       `json:"variant,omitempty"`
	Position levels.Vec3  `json:"position"`
	Rotation levels.Euler `json:"rotation,omitempty"`
}
