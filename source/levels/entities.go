package levels

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Typed gameplay entity properties. Runtime spawning, validation, the level
// checker, and the editor all decode through the built-in registry so they
// agree on the schema.

type EmptyProps struct{}

type SpawnProps struct {
	// Slot is 1..4 for Keen/co-op spawnpoints. Zero means "use list order" for
	// older levels whose spawn entities predate explicit slots.
	Slot int `json:"slot,omitempty"`
}

type VolumeProps struct {
	Size   *Vec3   `json:"size,omitempty"`
	Radius float32 `json:"radius,omitempty"`
	Offset *Vec3   `json:"offset,omitempty"`
}

// ResolveVolume returns the trigger box size or radius for an entity. The
// trigger volume is centred on the entity position plus Offset.
func (v VolumeProps) ResolveVolume(defaultSize Vec3) (Vec3, float32) {
	if v.Radius > 0 {
		return Vec3{}, v.Radius
	}
	if v.Size != nil {
		return *v.Size, 0
	}
	return defaultSize, 0
}

func (v VolumeProps) OffsetVector() Vec3 {
	if v.Offset == nil {
		return Vec3{}
	}
	return *v.Offset
}

type CheckpointProps struct {
	VolumeProps
	SaveState *bool `json:"save_state,omitempty"`
}

func (p CheckpointProps) SavesState() bool {
	return p.SaveState == nil || *p.SaveState
}

type ExitProps struct {
	VolumeProps
	TargetLevel string `json:"target_level"`
}

type SublevelDoorProps struct {
	VolumeProps
	TargetLevel string `json:"target_level"`
	TargetSpawn string `json:"target_spawn,omitempty"`
	ReturnSpawn string `json:"return_spawn,omitempty"`
}

type TransportDoorProps struct {
	VolumeProps
	Link           string `json:"link,omitempty"`
	TargetPosition *Vec3  `json:"target_position,omitempty"`
	TargetRotation *Euler `json:"target_rotation,omitempty"`
	// ExitPosition and ExitRotation describe the arrival gateway of THIS door:
	// where an actor emerges when sent here by another linked door.
	ExitPosition *Vec3   `json:"exit_position,omitempty"`
	ExitRotation *Euler  `json:"exit_rotation,omitempty"`
	Cooldown     float32 `json:"cooldown,omitempty"`
}

type PickupProps struct {
	Item   string `json:"item"`
	Amount int    `json:"amount,omitempty"`
	Score  int    `json:"score,omitempty"`
}

// KeyDoorProps describes a colored keycard door. The door blocks actors until
// one enters its volume carrying the matching key, which is consumed.
type KeyDoorProps struct {
	VolumeProps
	Key string `json:"key"`
}

// ValidKeyColor reports whether a key/door color is supported.
func ValidKeyColor(key string) bool {
	switch key {
	case "blue", "yellow", "red", "green":
		return true
	default:
		return false
	}
}

// SwitchProps links a triggerable switch to a key door or elevator.
type SwitchProps struct {
	VolumeProps
	Link     string  `json:"link"`
	Cooldown float32 `json:"cooldown,omitempty"`
	Once     bool    `json:"once,omitempty"`
}

// ElevatorWaypoint is one stop on an elevator's route. Position is the
// absolute centre of the platform volume.
type ElevatorWaypoint struct {
	Position Vec3    `json:"position"`
	Wait     float32 `json:"wait,omitempty"`
}

const (
	ElevatorActivationRider  = "rider"
	ElevatorActivationSwitch = "switch"
	ElevatorActivationAuto   = "auto"

	ElevatorModePingPong = "ping_pong"
	ElevatorModeLoop     = "loop"
)

// ElevatorProps describes a solid moving platform. Path is the preferred
// multi-waypoint route; TargetPosition is the legacy single-waypoint form.
type ElevatorProps struct {
	VolumeProps
	Path           []ElevatorWaypoint `json:"path,omitempty"`
	TargetPosition Vec3               `json:"target_position"`
	Activation     string             `json:"activation,omitempty"`
	Mode           string             `json:"mode,omitempty"`
	Speed          float32            `json:"speed,omitempty"`
	Wait           float32            `json:"wait,omitempty"`
}

type YorpProps struct {
	Patrol [][]float32 `json:"patrol,omitempty"`
}

func decodeStrict(raw json.RawMessage, out any) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return err
	}
	return nil
}

func decodeAs[T any](raw json.RawMessage) (any, error) {
	var props T
	if err := decodeStrict(raw, &props); err != nil {
		return nil, err
	}
	return props, nil
}

// DecodeEntityProps strictly decodes an entity's properties into the requested
// property struct type.
func DecodeEntityProps[T any](spec EntitySpec) (T, error) {
	var props T
	err := decodeStrict(spec.Properties, &props)
	return props, err
}

// BuiltinRegistry builds the shared registry of built-in gameplay entities.
func BuiltinRegistry() *Registry {
	r := NewRegistry()
	must := func(def EntityDefinition) {
		if err := r.Register(def); err != nil {
			panic(err)
		}
	}
	must(EntityDefinition{Type: "keen_spawn", DisplayName: "Keen Spawn", Category: "spawn", Decode: decodeAs[SpawnProps]})
	must(EntityDefinition{Type: "yorp_spawn", DisplayName: "Yorp Spawn", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "garg_spawn", DisplayName: "Garg Spawn", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "vorticon_spawn", DisplayName: "Vorticon Spawn", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "checkpoint", DisplayName: "Checkpoint", Category: "gameplay", Decode: decodeAs[CheckpointProps]})
	must(EntityDefinition{Type: "exit", DisplayName: "Level Exit", Category: "door", Decode: decodeAs[ExitProps]})
	must(EntityDefinition{Type: "level_exit", DisplayName: "Level Exit", Category: "door", Decode: decodeAs[ExitProps]})
	must(EntityDefinition{Type: "sublevel_door", DisplayName: "Sublevel Door", Category: "door", Decode: decodeAs[SublevelDoorProps]})
	must(EntityDefinition{Type: "transport_door", DisplayName: "Transport Door", Category: "door", Decode: decodeAs[TransportDoorProps]})
	must(EntityDefinition{Type: "key_door", DisplayName: "Key Door", Category: "door", Decode: decodeAs[KeyDoorProps]})
	must(EntityDefinition{Type: "switch", DisplayName: "Switch", Category: "gameplay", Decode: decodeAs[SwitchProps]})
	must(EntityDefinition{Type: "elevator", DisplayName: "Elevator", Category: "gameplay", Decode: decodeAs[ElevatorProps]})
	must(EntityDefinition{Type: "pickup", DisplayName: "Pickup", Category: "item", Decode: decodeAs[PickupProps]})
	must(EntityDefinition{Type: "yorp", DisplayName: "Yorp", Category: "enemy", Decode: decodeAs[YorpProps]})
	return r
}

// BuiltinEntityTypes lists the types offered by the editor palette.
func BuiltinEntityTypes() []EntityDefinition {
	r := BuiltinRegistry()
	out := r.Types()
	// Stable order for the editor palette.
	order := []string{
		"keen_spawn", "yorp_spawn", "garg_spawn", "vorticon_spawn", "checkpoint",
		"level_exit", "sublevel_door", "transport_door", "key_door",
		"switch", "elevator",
	}
	byType := make(map[string]EntityDefinition, len(out))
	for _, def := range out {
		byType[def.Type] = def
	}
	sorted := make([]EntityDefinition, 0, len(order))
	for _, t := range order {
		if def, ok := byType[t]; ok {
			sorted = append(sorted, def)
		}
	}
	return sorted
}

func validateVolume(props VolumeProps, entityID string, errs *[]error) {
	if props.Radius < 0 {
		*errs = append(*errs, fmt.Errorf("entity %q has negative trigger radius", entityID))
	}
	if props.Radius > 0 && props.Size != nil {
		*errs = append(*errs, fmt.Errorf("entity %q sets both trigger size and radius", entityID))
	}
	if props.Radius > 0 && (!GridWorld(props.Radius) || props.Radius == 0) {
		*errs = append(*errs, fmt.Errorf("entity %q trigger radius %v is not on the %.2fm grid", entityID, props.Radius, GridSize))
	}
	if props.Size != nil {
		if !props.Size.IsFinite() || props.Size[0] < 0 || props.Size[1] < 0 || props.Size[2] < 0 {
			*errs = append(*errs, fmt.Errorf("entity %q trigger size is invalid", entityID))
		} else if !GridVec3World(*props.Size) {
			*errs = append(*errs, fmt.Errorf("entity %q trigger size %v is not on the %.2fm grid", entityID, *props.Size, GridSize))
		}
	}
	if props.Offset != nil && (!props.Offset.IsFinite() || !GridVec3World(*props.Offset)) {
		*errs = append(*errs, fmt.Errorf("entity %q trigger offset %v is not on the %.2fm grid", entityID, *props.Offset, GridSize))
	}
}
