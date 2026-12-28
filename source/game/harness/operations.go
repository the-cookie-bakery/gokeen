// Package gameharness implements the game-specific side of the world harness:
// an owned overlay over an immutable authored level, safety validation, scoped
// discovery, and movement-aware path planning.
package gameharness

import "encoding/json"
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
	Position levels.Vec3  `json:"position"`
	Rotation levels.Euler `json:"rotation,omitempty"`
}

// ItemPayload describes one conjured pickup at the bottom center of its cell.
type ItemPayload struct {
	Item     string      `json:"item"`
	Position levels.Vec3 `json:"position"`
}

// EntityPayload describes a decorative, non-simulating showcase entity. Active
// actors, doors, elevators, switches, spawn markers, and scripted objects are
// deliberately not part of this allowlist.
type EntityPayload struct {
	Type     string       `json:"type"`
	Position levels.Vec3  `json:"position"`
	Rotation levels.Euler `json:"rotation,omitempty"`
	Kind     string       `json:"kind,omitempty"`
	State    string       `json:"state,omitempty"`
}

// StylePayload requests a presentation-only style override.
type StylePayload struct {
	Style string `json:"style"`
}

// FindEntitiesArgs is the input to the discovery read tool.
type FindEntitiesArgs struct {
	Query    string      `json:"query,omitempty"`
	Kinds    []string    `json:"kinds,omitempty"`
	Category string      `json:"category,omitempty"`
	Near     *NearFilter `json:"near,omitempty"`
	Limit    int         `json:"limit,omitempty"`
}

// NearFilter limits discovery to a sphere around position.
type NearFilter struct {
	Position levels.Vec3 `json:"position"`
	Radius   float32     `json:"radius"`
}

// InspectEntityArgs requests one result by stable handle.
type InspectEntityArgs struct {
	Handle string `json:"handle"`
}

// FindPathArgs requests a route. Target is a stable entity handle; To is used
// when Target is empty. Mode is "existing" or "build".
type FindPathArgs struct {
	From          levels.Vec3  `json:"from"`
	To            *levels.Vec3 `json:"to,omitempty"`
	Target        string       `json:"target,omitempty"`
	Mode          string       `json:"mode,omitempty"`
	MaxPlacements int          `json:"max_placements,omitempty"`
}

// EntityView is the public representation returned by discovery.
type EntityView struct {
	Handle    string       `json:"handle"`
	ID        string       `json:"id"`
	Source    string       `json:"source"`
	Kinds     []string     `json:"kinds"`
	Type      string       `json:"type"`
	Position  levels.Vec3  `json:"position"`
	Rotation  levels.Euler `json:"rotation,omitempty"`
	Protected bool         `json:"protected"`
	Owned     bool         `json:"owned"`
	Owner     string       `json:"owner,omitempty"`
	Style     string       `json:"style,omitempty"`
}

// PathStep is one movement action between adjacent path nodes.
type PathStep struct {
	Action string      `json:"action"`
	To     levels.Vec3 `json:"to"`
}

// Placement is a proposed tile addition. It is not applied by find_path.
type Placement struct {
	Kind     string       `json:"kind"`
	Position levels.Vec3  `json:"position"`
	Rotation levels.Euler `json:"rotation,omitempty"`
}

// PathResult reports a route and, in build mode, the placements required.
type PathResult struct {
	Found      bool        `json:"found"`
	From       levels.Vec3 `json:"from"`
	To         levels.Vec3 `json:"to"`
	Mode       string      `json:"mode"`
	Steps      []PathStep  `json:"steps,omitempty"`
	Placements []Placement `json:"placements,omitempty"`
	Note       string      `json:"note,omitempty"`
}

func objectSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object"}`)
}

func writeSchema(kind string) json.RawMessage {
	value, _ := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"expected_revision": map[string]any{"type": "integer", "minimum": 0},
			"operations": map[string]any{
				"type": "array", "minItems": 1,
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{"type": "string"}, "kind": map[string]any{"const": kind},
						"target": map[string]any{"type": "string"}, "payload": map[string]any{"type": "object"},
					},
					"required": []string{"id", "kind"},
				},
			},
		},
		"required": []string{"expected_revision", "operations"},
	})
	return value
}
