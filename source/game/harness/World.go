package gameharness

import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "fmt"
import "math"
import "sort"
import "strings"
import "sync"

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

	if config.Base != nil {

		base, err := cloneLevel(config.Base)
		if err == nil {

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

				if levels.ValidTileKind(kind) == true {
					w.allowedTileKinds[kind] = true
				} else {
					return nil, fmt.Errorf("gameharness.New: Invalid tile kind %q", kind)
				}

			}
			for _, item := range defaultOr(config.Items, defaultItems) {
				w.allowedItems[item] = true
			}
			for _, style := range config.Styles {
				w.allowedStyles[style] = true
			}
			return w, nil

		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("gameharness.New: Nil base level")
	}

}

// CurrentRevision implements harness.Backend.
func (w *World) CurrentRevision() harness.Revision {

	w.mu.Lock()
	defer w.mu.Unlock()
	return w.revision

}

// Tools implements harness.Backend. Read tools are domain queries; every write
// tool shares the atomic operations envelope enforced by harness.Service.
func (w *World) Tools(harness.Principal) []harness.Tool {
	return []harness.Tool{
		{Name: ToolFindEntities, Description: "Find authored or harness-created objects by query, kind, category, or proximity. Results use stable handles.", InputSchema: objectSchema()},
		{Name: ToolInspectEntity, Description: "Inspect one object by stable handle.", InputSchema: objectSchema()},
		{Name: ToolFindPath, Description: "Find a route for a Keen-sized character without a pogo. mode=build proposes floor placements without applying them.", InputSchema: objectSchema()},
		{Name: ToolPlaceTiles, Description: "Atomically add grid tiles. Existing authored content is immutable.", Write: true, InputSchema: writeSchema(OpPlaceTile)},
		{Name: ToolCreateEntities, Description: "Atomically add allowlisted decorative showcase entities. Never creates active actors.", Write: true, InputSchema: writeSchema(OpCreateEntity)},
		{Name: ToolSpawnItems, Description: "Atomically add allowlisted collectible pickups.", Write: true, InputSchema: writeSchema(OpSpawnItem)},
		{Name: ToolSetStyle, Description: "Set a reversible presentation-only style override on a static object.", Write: true, InputSchema: writeSchema(OpSetStyle)},
		{Name: ToolRemoveOwned, Description: "Remove only objects created by the harness under this principal.", Write: true, InputSchema: writeSchema(OpRemoveOwned)},
	}
}

// Read implements harness.Backend.
func (w *World) Read(principal harness.Principal, tool string, args json.RawMessage) (any, *harness.Rejection, error) {

	w.mu.Lock()
	defer w.mu.Unlock()
	authority := w.authority(principal.ID)
	switch tool {

	case ToolFindEntities:
		var input FindEntitiesArgs
		if err := decodeStrict(args, &input); err == nil {
			return w.findEntities(authority, input), nil, nil
		} else {
			return nil, rejection("invalid_arguments", err.Error()), nil
		}

	case ToolInspectEntity:
		var input InspectEntityArgs
		if err := decodeStrict(args, &input); err == nil {

			for _, view := range w.views(authority) {
				if view.Handle == input.Handle {
					return view, nil, nil
				}
			}
			return nil, rejection("not_found", fmt.Sprintf("no visible object with handle %q", input.Handle)), nil

		} else {
			return nil, rejection("invalid_arguments", err.Error()), nil
		}

	case ToolFindPath:
		var input FindPathArgs
		if err := decodeStrict(args, &input); err == nil {
			return w.readPath(authority, input)
		} else {
			return nil, rejection("invalid_arguments", err.Error()), nil
		}

	default:
		return nil, rejection("unknown_tool", fmt.Sprintf("unknown read tool %q", tool)), nil

	}

}

func (w *World) readPath(authority Authority, input FindPathArgs) (any, *harness.Rejection, error) {

	mode := input.Mode
	if mode == "" {
		mode = "existing"
	}
	if mode == "existing" || mode == "build" {

		target_position := levels.Vec3{}
		has_target := false
		if input.Target != "" {

			for _, view := range w.views(authority) {
				if view.Handle == input.Target {

					target_position = view.Position
					has_target = true
					break

				}
			}
			if has_target == false {
				return nil, rejection("not_found", fmt.Sprintf("no visible object with handle %q", input.Target)), nil
			}

		} else if input.To != nil {

			target_position = *input.To
			has_target = true

		}
		if has_target == true {

			if authority.Region == nil || authority.Region.Contains(input.From) == true {

				raw, err := w.findRawPath(w.current, input.From, target_position, mode == "build", input.MaxPlacements)
				if err == nil {

					result := PathResult{Found: raw.found, From: input.From, To: target_position, Mode: mode, Steps: raw.steps, Placements: raw.placements}
					if raw.found == false {

						result.Note = "no route using existing tiles; try mode=build if floor placement is permitted"
					} else if mode == "build" && len(raw.placements) == 0 {
						result.Note = "route already exists; no placements are required"
					}
					if mode == "build" && len(raw.placements) > 0 {

						protected := protectedFootprints(w.current)
						for _, placement := range raw.placements {

							payload := TilePayload{Kind: placement.Kind, Position: placement.Position, Rotation: placement.Rotation}
							if problem := validateTilePayload(authority, payload); problem == nil {

								cell, _ := gridCellFrom(placement.Position)
								if protected[cell] == false {

									if actorOverlapsCube(w.config.Occupancy(), placement.Position) == true {
										return nil, rejection("unsafe_plan", fmt.Sprintf("proposed placement %v overlaps an actor", placement.Position)), nil

									}
									for _, tile := range w.current.Tiles {
										if existing, ok := gridCellFrom(tile.Position); ok && existing == cell {
											return nil, rejection("unsafe_plan", fmt.Sprintf("proposed placement %v overlaps tile %q", placement.Position, tile.ID)), nil
										}
									}

								} else {
									return nil, rejection("unsafe_plan", fmt.Sprintf("proposed placement %v is inside an authored object's clearance", placement.Position)), nil

								}

							} else {
								return nil, rejection("unsafe_plan", "proposed placement is outside the allowed build area: "+problem.Message), nil

							}

						}

					}
					return result, nil, nil

				} else {
					return nil, rejection("no_path", err.Error()), nil

				}

			} else {
				return nil, rejection("outside_region", "path start is outside the permitted region"), nil

			}
		} else {
			return nil, rejection("invalid_arguments", "find_path requires target or to"), nil

		}

	} else {
		return nil, rejection("invalid_arguments", "mode must be existing or build"), nil
	}

}

// Prepare implements harness.Backend. It builds a complete candidate overlay
// off to the side and returns a commit closure that swaps it in atomically.
func (w *World) Prepare(principal harness.Principal, _ harness.Policy, revision harness.Revision, operations []harness.Operation) (harness.CommitFunc, harness.AbortFunc, *harness.Rejection, error) {

	w.mu.Lock()
	defer w.mu.Unlock()

	if revision == w.revision {

		authority := w.authority(principal.ID)
		next_overlay := cloneOverlay(w.overlay)
		next_order := append([]string(nil), w.order...)
		next_styles := cloneStyles(w.styleOverrides)
		next_sequence := w.sequence
		applied := make([]harness.Applied, 0, len(operations))
		var last_next *levels.Level

		for _, operation := range operations {
			switch operation.Kind {

			case OpPlaceTile:
				var payload TilePayload

				if err := decodeStrict(operation.Payload, &payload); err == nil {

					if w.allowedTileKinds[payload.Kind] == false {
						return nil, nil, rejection("forbidden_type", fmt.Sprintf("tile kind %q is not allowed", payload.Kind)), nil
					}
					if payload.Variant != "" && w.config.Resolver == nil {
						return nil, nil, rejection("invalid_placement", "tile variants require an asset resolver"), nil
					}
					if rejection_value := validateTilePayload(authority, payload); rejection_value != nil {
						return nil, nil, rejection_value, nil
					}
					next_sequence++
					handle := w.nextHandle(next_sequence)
					object := ownedObject{
						Handle: handle, OperationID: operation.ID, Kind: OpPlaceTile, Type: payload.Kind,
						Position: payload.Position, Rotation: payload.Rotation, Owner: principal.ID, Variant: payload.Variant,
						Transaction: fmt.Sprintf("%s-%d-%d", principal.ID, revision, next_sequence),
					}

					if rejection_value := w.validateAddition(principal, authority, next_overlay, next_styles, object, next_order); rejection_value == nil {

						next_overlay[handle] = object
						next_order = append(next_order, handle)

						applied = append(applied, harness.Applied{OperationID: operation.ID, Object: handle, Kind: operation.Kind})

					} else {
						return nil, nil, rejection_value, nil

					}

				} else {
					return nil, nil, rejection("invalid_arguments", fmt.Sprintf("operation %q: %v", operation.ID, err)), nil
				}

			case OpCreateEntity:
				var payload EntityPayload

				if err := decodeStrict(operation.Payload, &payload); err == nil {

					if payload.Type != "showcase" {
						return nil, nil, rejection("forbidden_type", fmt.Sprintf("entity type %q is not creatable; active actors and gameplay objects are excluded", payload.Type)), nil
					}
					if levels.ValidShowcaseKind(payload.Kind) == false || levels.ValidShowcaseState(payload.Kind, payload.State) == false {
						return nil, nil, rejection("invalid_arguments", "showcase kind or state is invalid"), nil
					}
					if rejection_value := validateEntityPayload(authority, payload); rejection_value != nil {
						return nil, nil, rejection_value, nil
					}
					next_sequence++
					handle := w.nextHandle(next_sequence)
					object := ownedObject{
						Handle: handle, OperationID: operation.ID, Kind: OpCreateEntity, Type: "showcase",
						Position: payload.Position, Rotation: payload.Rotation, ShowcaseKind: payload.Kind,
						ShowcaseState: payload.State, Owner: principal.ID,
						Transaction: fmt.Sprintf("%s-%d-%d", principal.ID, revision, next_sequence),
					}

					if rejection_value := w.validateAddition(principal, authority, next_overlay, next_styles, object, next_order); rejection_value == nil {

						next_overlay[handle] = object
						next_order = append(next_order, handle)

						applied = append(applied, harness.Applied{OperationID: operation.ID, Object: handle, Kind: operation.Kind})

					} else {
						return nil, nil, rejection_value, nil

					}

				} else {
					return nil, nil, rejection("invalid_arguments", fmt.Sprintf("operation %q: %v", operation.ID, err)), nil
				}

			case OpSpawnItem:
				var payload ItemPayload

				if err := decodeStrict(operation.Payload, &payload); err == nil {

					if w.allowedItems[payload.Item] == false {
						return nil, nil, rejection("forbidden_type", fmt.Sprintf("item %q is not allowed", payload.Item)), nil
					}
					if rejection_value := validateItemPayload(authority, payload); rejection_value != nil {
						return nil, nil, rejection_value, nil
					}
					next_sequence++
					handle := w.nextHandle(next_sequence)
					object := ownedObject{
						Handle: handle, OperationID: operation.ID, Kind: OpSpawnItem, Type: "pickup",
						Position: payload.Position, Item: payload.Item, Owner: principal.ID,
						Transaction: fmt.Sprintf("%s-%d-%d", principal.ID, revision, next_sequence),
					}

					if rejection_value := w.validateAddition(principal, authority, next_overlay, next_styles, object, next_order); rejection_value == nil {

						next_overlay[handle] = object
						next_order = append(next_order, handle)

						applied = append(applied, harness.Applied{OperationID: operation.ID, Object: handle, Kind: operation.Kind})

					} else {
						return nil, nil, rejection_value, nil

					}

				} else {
					return nil, nil, rejection("invalid_arguments", fmt.Sprintf("operation %q: %v", operation.ID, err)), nil
				}

			case OpSetStyle:
				var payload StylePayload

				if err := decodeStrict(operation.Payload, &payload); err == nil {

					if w.allowedStyles[payload.Style] == false {
						return nil, nil, rejection("forbidden_type", fmt.Sprintf("style %q is not allowed", payload.Style)), nil
					}
					if rejection_value := w.validateStyleTarget(authority, next_overlay, operation.Target); rejection_value != nil {
						return nil, nil, rejection_value, nil
					}
					next_styles[operation.Target] = payload.Style

					applied = append(applied, harness.Applied{OperationID: operation.ID, Object: operation.Target, Kind: operation.Kind})

				} else {
					return nil, nil, rejection("invalid_arguments", fmt.Sprintf("operation %q: %v", operation.ID, err)), nil
				}

			case OpRemoveOwned:
				object, exists := next_overlay[operation.Target]

				if exists == true && strings.HasPrefix(operation.Target, "hx_") == true {

					if object.Owner != principal.ID {
						return nil, nil, rejection("not_owned", fmt.Sprintf("object %q belongs to another principal", operation.Target)), nil
					}
					if authority.Region != nil && authority.Region.Contains(object.Position) == false {
						return nil, nil, rejection("outside_region", "object is outside the permitted region"), nil
					}
					if actorOverlapsCube(w.config.Occupancy(), object.Position) || actorStandsOnCube(w.config.Occupancy(), object.Position) {
						return nil, nil, rejection("actor_occupied", "an actor overlaps or is supported by the object being removed"), nil
					}
					delete(next_overlay, operation.Target)
					delete(next_styles, operation.Target)
					next_order = removeString(next_order, operation.Target)

					applied = append(applied, harness.Applied{OperationID: operation.ID, Object: operation.Target, Kind: operation.Kind})

				} else {
					return nil, nil, rejection("not_owned", fmt.Sprintf("object %q is not harness-created and cannot be removed", operation.Target)), nil
				}

			default:
				return nil, nil, rejection("forbidden_operation", fmt.Sprintf("operation kind %q is not supported", operation.Kind)), nil

			}
		}

		next_level, err := w.buildEffective(next_overlay, next_order, next_styles)

		if err == nil {
			if err := next_level.Validate(w.config.Resolver, levels.BuiltinRegistry()); err == nil {

				if rejection_value := w.validateSafety(authority, next_level, next_overlay); rejection_value != nil {
					return nil, nil, rejection_value, nil
				}
				last_next = next_level

				commit := func() (harness.CommitResult, error) {

					w.mu.Lock()
					defer w.mu.Unlock()
					if w.revision == revision {

						if w.config.Apply != nil {

							if err := w.config.Apply(w.current, last_next); err != nil {
								return harness.CommitResult{}, err
							}
						}
						w.overlay = next_overlay
						w.order = next_order
						w.styleOverrides = next_styles
						w.sequence = next_sequence
						w.current = last_next
						w.revision++
						return harness.CommitResult{Revision: w.revision, Applied: applied}, nil

					} else {

						return harness.CommitResult{}, fmt.Errorf("gameharness.World.Prepare: Stale revision at commit")
					}

				}
				abort := func() {}
				return commit, abort, nil, nil

			} else {

				return nil, nil, rejection("invalid_world", err.Error()), nil
			}
		} else {

			return nil, nil, rejection("invalid_world", err.Error()), nil
		}

	} else {
		return nil, nil, rejection("stale_revision", "world changed before staging"), nil
	}

}

func (w *World) nextHandle(sequence uint64) string {
	return fmt.Sprintf("hx_%06d", sequence)
}

func (w *World) validateStyleTarget(authority Authority, overlay map[string]ownedObject, target string) *harness.Rejection {

	if target != "" {

		if object, exists := overlay[target]; exists == true {

			if authority.Region == nil || authority.Region.Contains(object.Position) == true {
				return nil
			} else {
				return rejection("outside_region", "target is outside the permitted region")
			}

		}
		if strings.HasPrefix(target, "hx_") == false {

			view, found := w.baseViewForHandle(target)
			if found == true {

				if authority.Region != nil && authority.Region.Contains(view.Position) == false {
					return rejection("outside_region", "target is outside the permitted region")
				}
				if containsString(view.Kinds, "actor") || containsString(view.Kinds, "item") || containsString(view.Kinds, "door") {
					return rejection("protected_object", "styles cannot be applied to actors, pickups, or doors")

				}
				return nil

			} else {

				return rejection("not_found", fmt.Sprintf("handle %q does not exist", target))
			}

		} else {

			return rejection("not_found", fmt.Sprintf("handle %q does not exist", target))
		}

	} else {
		return rejection("invalid_target", "set_style requires a target handle")
	}

}

func (w *World) validateAddition(principal harness.Principal, authority Authority, overlay map[string]ownedObject, styles map[string]string, object ownedObject, order []string) *harness.Rejection {

	owned, tiles, items, entities := 0, 0, 0, 0
	for _, existing := range overlay {

		if existing.Owner != principal.ID {
			continue
		}
		owned++
		switch existing.Kind {

		case OpPlaceTile:
			tiles++

		case OpSpawnItem:
			items++

		case OpCreateEntity:
			entities++

		}

	}

	budget := authority.Budget
	if owned < budget.MaxOwned {

		switch object.Kind {

		case OpPlaceTile:
			if tiles >= budget.MaxTiles {
				return rejection("budget_exhausted", fmt.Sprintf("tile budget reached (%d)", budget.MaxTiles))
			}

		case OpSpawnItem:
			if items >= budget.MaxItems {
				return rejection("budget_exhausted", fmt.Sprintf("item budget reached (%d)", budget.MaxItems))
			}

		case OpCreateEntity:
			if entities >= budget.MaxEntities {
				return rejection("budget_exhausted", fmt.Sprintf("entity budget reached (%d)", budget.MaxEntities))
			}

		}

		next_level, err := w.buildEffective(overlay, order, styles)
		if err == nil {

			cell, _ := gridCellFrom(object.Position)
			// No additions may occupy a half-space already used by an authored tile or
			// another overlay solid. Items and showcase entities must stand on support.
			for _, tile := range next_level.Tiles {

				other, ok := gridCellFrom(tile.Position)
				if ok == false {
					continue
				}
				if other == cell {
					if object.Kind == OpPlaceTile || solidKind(tile.Kind) || solidKind(object.Type) {
						return rejection("cell_occupied", fmt.Sprintf("cell %v already contains tile %q", object.Position, tile.ID))
					}
				}
				if object.Kind == OpSpawnItem || object.Kind == OpCreateEntity {
					if solidKind(tile.Kind) && (other == gridCell{cell.X, cell.Y, cell.Z} || other == gridCell{cell.X, cell.Y + 1, cell.Z}) {
						return rejection("cell_occupied", "addition would overlap solid geometry")
					}
				}

			}
			for _, entity := range next_level.Entities {

				other, ok := gridCellFrom(entity.Transform.Position)
				if ok && other == cell {
					return rejection("cell_occupied", fmt.Sprintf("cell %v already contains entity %q", object.Position, entity.ID))
				}

			}
			protected := protectedFootprints(w.base)
			switch object.Kind {

			case OpPlaceTile:
				if protected[cell] == true {
					return rejection("protected_area", fmt.Sprintf("cell %v overlaps an authored object or its clearance", object.Position))
				}
				if solidKind(object.Type) && actorOverlapsCube(w.config.Occupancy(), object.Position) {
					return rejection("actor_occupied", "an actor occupies the placement cell")
				}

			case OpSpawnItem, OpCreateEntity:
				if protected[cell] == true {
					return rejection("protected_area", fmt.Sprintf("cell %v overlaps an authored object or its clearance", object.Position))
				}
				if hasSupportIn(next_level, object.Position) == false {
					return rejection("no_support", "collectibles and props must have a solid tile directly below them")
				}
				if actorOverlapsCube(w.config.Occupancy(), object.Position) == true {
					return rejection("actor_occupied", "an actor occupies the placement cell")
				}

			}
			return nil

		} else {

			return rejection("invalid_world", err.Error())
		}

	} else {
		return rejection("budget_exhausted", fmt.Sprintf("object budget reached (%d)", budget.MaxOwned))
	}

}

func (w *World) validateSafety(authority Authority, next *levels.Level, overlay map[string]ownedObject) *harness.Rejection {
	// Removal must not pull support from under an actor or leave an actor inside
	// something that disappeared. Additions are checked against occupancy above.
	actors := w.config.Occupancy()
	for _, actor := range actors {
		if actorOverlapsCube([]ActorView{actor}, actor.Position) == true {
			// Defensive only; an actor always overlaps its own cube center.
		}
	}
	// Preserve every previously connected pair of authored landmarks and live
	// actors. Additions may create new connections, but may not cut old ones.
	base_graph := buildTileGraph(w.base, nil)
	next_graph := buildTileGraph(next, nil)
	base_anchors := anchorPositions(w.base)
	for _, actor := range actors {
		base_anchors = append(base_anchors, actor.Position)
	}
	base_components := base_graph.components()
	next_components := next_graph.components()
	groups := make(map[int][]footNode)
	for _, position := range base_anchors {

		node, ok := base_graph.nearestNode(position)
		if ok == false {
			continue
		}
		component := base_components[node]
		groups[component] = append(groups[component], node)

	}
	for _, nodes := range groups {

		if len(nodes) < 2 {
			continue
		}
		required := -1
		for _, node := range nodes {

			position := levels.Vec3{float32(node.X), float32(node.Y), float32(node.Z)}

			next_node, ok := next_graph.nearestNode(position)
			if ok == true {

				component := next_components[next_node]
				if required == -1 {
					required = component
				} else if component != required {

					return rejection("connectivity_broken", "edit would disconnect previously reachable authored landmarks or actors")
				}

			} else {
				// The anchor itself may be inside a new wall; reject because this
				// would destroy an existing landmark's local access.
				return rejection("connectivity_broken", fmt.Sprintf("authored or actor position %v lost walkable access", node))
			}

		}

	}
	return nil

}

// views returns scoped public views of authored and overlay objects.
func (w *World) views(authority Authority) []EntityView {

	out := make([]EntityView, 0, len(w.current.Tiles)+len(w.current.Entities))
	for _, tile := range w.base.Tiles {

		view := EntityView{
			Handle: "base/tile/" + tile.ID, ID: tile.ID, Source: "base",
			Kinds: []string{"tile", "tile:" + tile.Kind}, Type: tile.Kind,
			Position: tile.Position, Rotation: tile.Rotation, Protected: true,
			Style: w.base.Style, Variant: tile.Variant,
		}
		if authority.Region == nil || authority.Region.Contains(tile.Position) {
			out = append(out, view)
		}

	}
	for _, entity := range w.base.Entities {

		category := entityCategory(entity.Type)
		kinds := []string{"entity", "entity:" + entity.Type, category}
		if entity.Type == "pickup" {

			var pickup levels.PickupProps
			if json.Unmarshal(entity.Properties, &pickup) == nil {
				kinds = append(kinds, "item:"+pickup.Item)
			}

		}
		view := EntityView{
			Handle: "base/entity/" + entity.ID, ID: entity.ID, Source: "base",
			Kinds: kinds, Type: entity.Type,
			Position: entity.Transform.Position, Rotation: entity.Transform.Rotation,
			Protected: true, Style: w.base.Style,
		}
		if authority.Region == nil || authority.Region.Contains(view.Position) {
			out = append(out, view)
		}

	}
	for _, handle := range w.order {

		object := w.overlay[handle]
		category := "entity"
		kinds := []string{"entity", "entity:" + object.Type, category}
		type_name := object.Type
		switch object.Kind {

		case OpPlaceTile:
			kinds = []string{"tile", "tile:" + object.Type}
			type_name = object.Type

		case OpSpawnItem:
			kinds = []string{"entity", "item", "item:" + object.Item}
			type_name = object.Item

		case OpCreateEntity:
			kinds = []string{"entity", "showcase"}
			type_name = "showcase:" + object.ShowcaseKind

		}
		if authority.Region != nil && authority.Region.Contains(object.Position) == false {
			continue
		}
		style := w.styleOverrides[handle]
		out = append(out, EntityView{
			Handle: handle, ID: handle, Source: "harness", Kinds: kinds, Type: type_name,
			Position: object.Position, Rotation: object.Rotation, Owned: true,
			Owner: string(object.Owner), Style: style, Variant: object.Variant,
		})

	}
	// Base style overrides are reflected in discovery without rewriting base.
	for index := range out {
		if out[index].Source == "base" {
			if style, ok := w.styleOverrides[out[index].Handle]; ok == true {
				out[index].Style = style
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {

		if out[i].Source == out[j].Source {
			return out[i].ID < out[j].ID
		} else {
			return out[i].Source < out[j].Source
		}

	})
	return out

}

func (w *World) baseViewForHandle(handle string) (EntityView, bool) {

	authority := Authority{}
	for _, view := range w.views(authority) {
		if view.Handle == handle && view.Source == "base" {
			return view, true
		}
	}
	return EntityView{}, false

}

func (w *World) findEntities(authority Authority, input FindEntitiesArgs) []EntityView {

	limit := input.Limit
	if limit <= 0 || limit > 100 {
		limit = 32
	}
	kinds := make(map[string]bool, len(input.Kinds))
	for _, kind := range input.Kinds {
		kinds[kind] = true
	}
	out := make([]EntityView, 0, limit)
	for _, view := range w.views(authority) {

		if matchesQuery(input.Query, view.ID, view.Handle, view.Type, strings.Join(view.Kinds, " ")) == false {
			continue
		}
		if input.Category != "" && containsString(view.Kinds, input.Category) == false {
			continue
		}
		if len(kinds) > 0 {

			matched := false
			for _, kind := range view.Kinds {
				if kinds[kind] == true {

					matched = true
					break

				}
			}
			if matched == false {

				continue
			}

		}
		if input.Near != nil {

			dx := float64(view.Position[0] - input.Near.Position[0])
			dy := float64(view.Position[1] - input.Near.Position[1])
			dz := float64(view.Position[2] - input.Near.Position[2])
			if math.Sqrt(dx*dx+dy*dy+dz*dz) > float64(input.Near.Radius) {
				continue
			}

		}
		out = append(out, view)

		if len(out) == limit {
			break
		}

	}
	return out

}

// findRawPath plans on the effective level. In build mode it may add a floor
// under an otherwise empty adjacent column; those placements are returned and
// never installed by this function.
func (w *World) findRawPath(level *levels.Level, from_position, to_position levels.Vec3, is_build bool, max_placements int) (rawPlan, error) {

	if len(level.Geometry) <= 0 {

		graph := buildTileGraph(level, nil)

		start, ok := graph.nearestNode(from_position)
		if ok == true {

			goal, ok := graph.nearestNode(to_position)
			if ok == true {

				if is_build == false {
					return searchGraph(graph, start, goal, false, 0), nil
				}
				if max_placements <= 0 {
					max_placements = 12

				}
				return searchGraphWithBuilding(graph, start, goal, max_placements), nil

			} else {

				return rawPlan{}, fmt.Errorf("gameharness.World.FindPath: No walkable target near %v", to_position)
			}

		} else {

			return rawPlan{}, fmt.Errorf("gameharness.World.FindPath: No walkable start near %v", from_position)
		}

	} else {
		return rawPlan{}, fmt.Errorf("gameharness.World.FindPath: Tile-grid planner does not model geometry instances")
	}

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

	if next != nil {

		w.mu.Lock()
		defer w.mu.Unlock()
		cloned, err := cloneLevel(next)
		if err == nil {

			w.base = cloned

			base_again, err := cloneLevel(cloned)
			if err == nil {

				w.current = base_again
				w.overlay = make(map[string]ownedObject)
				w.order = nil
				w.styleOverrides = make(map[string]string)

				w.revision++
				return nil

			} else {
				return err

			}

		} else {

			return err
		}

	} else {
		return fmt.Errorf("gameharness.World.SyncBase: Nil base level")
	}

}

// Reset is an administrative operation outside the model tool surface. It
// removes every overlay object, restores the effective level to the authored
// base, and advances the revision.
func (w *World) Reset() error {

	w.mu.Lock()
	defer w.mu.Unlock()

	base, err := cloneLevel(w.base)
	if err == nil {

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

	} else {
		return err
	}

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
	if err == nil {

		for _, handle := range order {

			object, exists := overlay[handle]
			if exists == false {
				continue
			}
			switch object.Kind {

			case OpPlaceTile:
				next.Tiles = append(next.Tiles, levels.TileSpec{
					ID: "hx_" + object.Handle, Kind: object.Type, Variant: object.Variant,
					Position: object.Position, Rotation: object.Rotation,
				})

			case OpCreateEntity:
				props := map[string]any{"kind": object.ShowcaseKind}
				if object.ShowcaseState != "" {
					props["state"] = object.ShowcaseState
				}
				raw, err := json.Marshal(props)

				if err == nil {
					next.Entities = append(next.Entities, levels.EntitySpec{
						ID: "hx_" + object.Handle, Type: "showcase",
						Transform:  levels.TransformSpec{Position: object.Position, Rotation: object.Rotation},
						Properties: raw,
					})
				} else {
					return nil, err
				}

			case OpSpawnItem:
				raw, err := json.Marshal(levels.PickupProps{Item: object.Item})
				if err == nil {
					next.Entities = append(next.Entities, levels.EntitySpec{
						ID: "hx_" + object.Handle, Type: "pickup",
						Transform:  levels.TransformSpec{Position: object.Position},
						Properties: raw,
					})
				} else {
					return nil, err
				}

			}

		}
		// Style overrides are currently presentation metadata. They are kept in the
		// overlay and returned by discovery; authored tiles and gameplay entities
		// are not rewritten because the level schema has a single global style.

		_ = styles
		return next, nil

	} else {
		return nil, err
	}

}
