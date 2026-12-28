package gameharness

import "bytes"
import "encoding/json"
import "fmt"
import "sort"
import "strings"
import "sync"

import "gokeen/harness"
import "gokeen/levels"

// Box is an inclusive axis-aligned region in world coordinates.
type Box struct {
	Min [3]float32 `json:"min"`
	Max [3]float32 `json:"max"`
}

// Contains reports whether point lies inside the box.
func (b Box) Contains(point levels.Vec3) bool {
	return point[0] >= b.Min[0] && point[0] <= b.Max[0] &&
		point[1] >= b.Min[1] && point[1] <= b.Max[1] &&
		point[2] >= b.Min[2] && point[2] <= b.Max[2]
}

// Budget limits objects owned by one principal. Non-positive values use the
// defaults chosen by the world when it is constructed.
type Budget struct {
	MaxOwned    int `json:"max_owned,omitempty"`
	MaxTiles    int `json:"max_tiles,omitempty"`
	MaxItems    int `json:"max_items,omitempty"`
	MaxEntities int `json:"max_entities,omitempty"`
}

// Authority is the principal-specific write region and ownership budget.
type Authority struct {
	Region *Box   `json:"region,omitempty"`
	Budget Budget `json:"budget,omitempty"`
}

// AuthorityProvider resolves current live authority for a principal. It lets an
// adapter keep an NPC's permitted region around the moving character.
type AuthorityProvider func(harness.PrincipalID) Authority

// ActorView is a live actor capsule used for occupancy and trapping checks.
type ActorView struct {
	ID       string      `json:"id"`
	Position levels.Vec3 `json:"position"`
	Radius   float32     `json:"radius"`
	Height   float32     `json:"height,omitempty"`
}

// OccupancyProvider returns the actors currently present in the live world.
type OccupancyProvider func() []ActorView

// ApplyFunc installs a committed effective level into an external runtime. It
// must validate before changing runtime state and return an error without side
// effects when installation fails.
type ApplyFunc func(previous, next *levels.Level) error

// Config configures one authored world.
type Config struct {
	Base      *levels.Level
	Authority AuthorityProvider
	Occupancy OccupancyProvider
	Apply     ApplyFunc
	Styles    []string
	TileKinds []string
	Items     []string
}

// Defaults used when budgets omit a limit.
const (
	DefaultMaxOwned    = 64
	DefaultMaxTiles    = 48
	DefaultMaxItems    = 16
	DefaultMaxEntities = 8
)

var defaultTileKinds = []string{"floor", "wall", "high", "cover", "tunnel", "ramp", "platform", "pole"}
var defaultItems = []string{"pizza", "battery", "soda", "chocolate", "teddy"}

// ownedObject is one overlay addition. baseHandle is empty for additions.
type ownedObject struct {
	Handle        string
	OperationID   string
	Kind          string
	Type          string
	Position      levels.Vec3
	Rotation      levels.Euler
	Item          string
	ShowcaseKind  string
	ShowcaseState string
	Style         string
	Owner         harness.PrincipalID
	Transaction   string
}

// World is an in-memory harness backend over an immutable authored level. It
// never mutates Config.Base. External adapters can install committed effective
// levels through Config.Apply.
type World struct {
	mu               sync.Mutex
	config           Config
	base             *levels.Level
	current          *levels.Level
	overlay          map[string]ownedObject
	order            []string
	styleOverrides   map[string]string
	revision         harness.Revision
	sequence         uint64
	allowedTileKinds map[string]bool
	allowedItems     map[string]bool
	allowedStyles    map[string]bool
}

// New constructs a world at revision zero. Base is cloned and validated on the
// first transaction; callers normally pass an already validated authored level.
func New(config Config) (*World, error) {
	if config.Base == nil {
		return nil, fmt.Errorf("gameharness.New: nil base level")
	}
	base, err := cloneLevel(config.Base)
	if err != nil {
		return nil, err
	}
	if config.Authority == nil {
		config.Authority = func(harness.PrincipalID) Authority { return Authority{} }
	}
	if config.Occupancy == nil {
		config.Occupancy = func() []ActorView { return nil }
	}
	w := &World{
		config: config, base: base, current: base,
		overlay: make(map[string]ownedObject), styleOverrides: make(map[string]string),
		allowedTileKinds: make(map[string]bool), allowedItems: make(map[string]bool),
		allowedStyles: make(map[string]bool),
	}
	for _, kind := range defaultOr(config.TileKinds, defaultTileKinds) {
		if levels.ValidTileKind(kind) == false {
			return nil, fmt.Errorf("gameharness.New: invalid tile kind %q", kind)
		}
		w.allowedTileKinds[kind] = true
	}
	for _, item := range defaultOr(config.Items, defaultItems) {
		w.allowedItems[item] = true
	}
	for _, style := range config.Styles {
		w.allowedStyles[style] = true
	}
	return w, nil
}

func defaultOr(value, fallback []string) []string {
	if len(value) == 0 {
		return fallback
	}
	return value
}

// Base returns a deep copy of the immutable authored level.
func (w *World) Base() *levels.Level {
	w.mu.Lock()
	defer w.mu.Unlock()
	cloned, _ := cloneLevel(w.base)
	return cloned
}

// Effective returns a deep copy of the current authored-plus-overlay level.
func (w *World) Effective() *levels.Level {
	w.mu.Lock()
	defer w.mu.Unlock()
	cloned, _ := cloneLevel(w.current)
	return cloned
}

// Revision returns the committed revision.
func (w *World) Revision() harness.Revision {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.revision
}

// Owned returns the handles created by the harness in creation order.
func (w *World) Owned() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.order...)
}

// SyncBase adopts an externally edited document as the new immutable base and
// clears the overlay. Editor adapters call it after human edits, undo, or redo.
// It does not call Config.Apply because the external document already owns the
// resulting level state.
func (w *World) SyncBase(next *levels.Level) error {
	if next == nil {
		return fmt.Errorf("gameharness.World.SyncBase: nil base level")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	cloned, err := cloneLevel(next)
	if err != nil {
		return err
	}
	w.base = cloned
	baseAgain, err := cloneLevel(cloned)
	if err != nil {
		return err
	}
	w.current = baseAgain
	w.overlay = make(map[string]ownedObject)
	w.order = nil
	w.styleOverrides = make(map[string]string)
	w.revision++
	return nil
}

// Reset is an administrative operation outside the model tool surface. It
// removes every overlay object, restores the effective level to the authored
// base, and advances the revision.
func (w *World) Reset() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	base, err := cloneLevel(w.base)
	if err != nil {
		return err
	}
	if w.config.Apply != nil {
		if err := w.config.Apply(w.current, base); err != nil {
			return err
		}
	}
	w.overlay = make(map[string]ownedObject)
	w.order = nil
	w.styleOverrides = make(map[string]string)
	w.current = base
	w.revision++
	return nil
}

func cloneLevel(level *levels.Level) (*levels.Level, error) {
	data, err := json.Marshal(level)
	if err != nil {
		return nil, err
	}
	var cloned levels.Level
	if err := json.Unmarshal(data, &cloned); err != nil {
		return nil, err
	}
	return &cloned, nil
}

func (w *World) authority(principal harness.PrincipalID) Authority {
	authority := w.config.Authority(principal)
	budget := authority.Budget
	if budget.MaxOwned <= 0 {
		budget.MaxOwned = DefaultMaxOwned
	}
	if budget.MaxTiles <= 0 {
		budget.MaxTiles = DefaultMaxTiles
	}
	if budget.MaxItems <= 0 {
		budget.MaxItems = DefaultMaxItems
	}
	if budget.MaxEntities <= 0 {
		budget.MaxEntities = DefaultMaxEntities
	}
	authority.Budget = budget
	return authority
}

// buildEffective composes authored content with overlay additions and style
// overrides. It is pure: no World field is changed.
func (w *World) buildEffective(overlay map[string]ownedObject, order []string, styles map[string]string) (*levels.Level, error) {
	next, err := cloneLevel(w.base)
	if err != nil {
		return nil, err
	}
	for _, handle := range order {
		object, exists := overlay[handle]
		if exists == false {
			continue
		}
		switch object.Kind {
		case OpPlaceTile:
			next.Tiles = append(next.Tiles, levels.TileSpec{
				ID: "hx_" + object.Handle, Kind: object.Type,
				Position: object.Position, Rotation: object.Rotation,
			})
		case OpCreateEntity:
			props := map[string]any{"kind": object.ShowcaseKind}
			if object.ShowcaseState != "" {
				props["state"] = object.ShowcaseState
			}
			raw, err := json.Marshal(props)
			if err != nil {
				return nil, err
			}
			next.Entities = append(next.Entities, levels.EntitySpec{
				ID: "hx_" + object.Handle, Type: "showcase",
				Transform:  levels.TransformSpec{Position: object.Position, Rotation: object.Rotation},
				Properties: raw,
			})
		case OpSpawnItem:
			raw, err := json.Marshal(levels.PickupProps{Item: object.Item})
			if err != nil {
				return nil, err
			}
			next.Entities = append(next.Entities, levels.EntitySpec{
				ID: "hx_" + object.Handle, Type: "pickup",
				Transform:  levels.TransformSpec{Position: object.Position},
				Properties: raw,
			})
		}
	}
	// Style overrides are currently presentation metadata. They are kept in the
	// overlay and returned by discovery; authored tiles and gameplay entities
	// are not rewritten because the level schema has a single global style.
	_ = styles
	return next, nil
}

func cloneOverlay(source map[string]ownedObject) map[string]ownedObject {
	out := make(map[string]ownedObject, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out
}

func cloneStyles(source map[string]string) map[string]string {
	out := make(map[string]string, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out
}

func decodeStrict(data []byte, target any) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return fmt.Errorf("empty payload")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return nil
}

func sortedKeys(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func matchesQuery(query string, fields ...string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return true
	}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}
	return false
}
