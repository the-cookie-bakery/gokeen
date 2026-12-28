package gameharness

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"gokeen/harness"
	"gokeen/levels"
)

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
		if err := decodeStrict(args, &input); err != nil {
			return nil, rejection("invalid_arguments", err.Error()), nil
		}
		return w.findEntities(authority, input), nil, nil
	case ToolInspectEntity:
		var input InspectEntityArgs
		if err := decodeStrict(args, &input); err != nil {
			return nil, rejection("invalid_arguments", err.Error()), nil
		}
		for _, view := range w.views(authority) {
			if view.Handle == input.Handle {
				return view, nil, nil
			}
		}
		return nil, rejection("not_found", fmt.Sprintf("no visible object with handle %q", input.Handle)), nil
	case ToolFindPath:
		var input FindPathArgs
		if err := decodeStrict(args, &input); err != nil {
			return nil, rejection("invalid_arguments", err.Error()), nil
		}
		return w.readPath(authority, input)
	default:
		return nil, rejection("unknown_tool", fmt.Sprintf("unknown read tool %q", tool)), nil
	}
}

func (w *World) readPath(authority Authority, input FindPathArgs) (any, *harness.Rejection, error) {
	mode := input.Mode
	if mode == "" {
		mode = "existing"
	}
	if mode != "existing" && mode != "build" {
		return nil, rejection("invalid_arguments", "mode must be existing or build"), nil
	}
	targetPosition := levels.Vec3{}
	hasTarget := false
	if input.Target != "" {
		for _, view := range w.views(authority) {
			if view.Handle == input.Target {
				targetPosition = view.Position
				hasTarget = true
				break
			}
		}
		if hasTarget == false {
			return nil, rejection("not_found", fmt.Sprintf("no visible object with handle %q", input.Target)), nil
		}
	} else if input.To != nil {
		targetPosition = *input.To
		hasTarget = true
	}
	if hasTarget == false {
		return nil, rejection("invalid_arguments", "find_path requires target or to"), nil
	}
	if authority.Region != nil && authority.Region.Contains(input.From) == false {
		return nil, rejection("outside_region", "path start is outside the permitted region"), nil
	}
	raw, err := w.findRawPath(w.current, input.From, targetPosition, mode == "build", input.MaxPlacements)
	if err != nil {
		return nil, rejection("no_path", err.Error()), nil
	}
	result := PathResult{Found: raw.found, From: input.From, To: targetPosition, Mode: mode, Steps: raw.steps, Placements: raw.placements}
	if raw.found == false {
		result.Note = "no route using existing tiles; try mode=build if floor placement is permitted"
	} else if mode == "build" && len(raw.placements) == 0 {
		result.Note = "route already exists; no placements are required"
	}
	if mode == "build" && len(raw.placements) > 0 {
		protected := protectedFootprints(w.current)
		for _, placement := range raw.placements {
			payload := TilePayload{Kind: placement.Kind, Position: placement.Position, Rotation: placement.Rotation}
			if problem := validateTilePayload(authority, payload); problem != nil {
				return nil, rejection("unsafe_plan", "proposed placement is outside the allowed build area: "+problem.Message), nil
			}
			cell, _ := gridCellFrom(placement.Position)
			if protected[cell] {
				return nil, rejection("unsafe_plan", fmt.Sprintf("proposed placement %v is inside an authored object's clearance", placement.Position)), nil
			}
			if actorOverlapsCube(w.config.Occupancy(), placement.Position) {
				return nil, rejection("unsafe_plan", fmt.Sprintf("proposed placement %v overlaps an actor", placement.Position)), nil
			}
			for _, tile := range w.current.Tiles {
				if existing, ok := gridCellFrom(tile.Position); ok && existing == cell {
					return nil, rejection("unsafe_plan", fmt.Sprintf("proposed placement %v overlaps tile %q", placement.Position, tile.ID)), nil
				}
			}
		}
	}
	return result, nil, nil
}

func rejection(code, message string) *harness.Rejection {
	return &harness.Rejection{Code: code, Message: message}
}

// Prepare implements harness.Backend. It builds a complete candidate overlay
// off to the side and returns a commit closure that swaps it in atomically.
func (w *World) Prepare(principal harness.Principal, _ harness.Policy, revision harness.Revision, operations []harness.Operation) (harness.CommitFunc, harness.AbortFunc, *harness.Rejection, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if revision != w.revision {
		return nil, nil, rejection("stale_revision", "world changed before staging"), nil
	}
	authority := w.authority(principal.ID)
	nextOverlay := cloneOverlay(w.overlay)
	nextOrder := append([]string(nil), w.order...)
	nextStyles := cloneStyles(w.styleOverrides)
	nextSequence := w.sequence
	applied := make([]harness.Applied, 0, len(operations))
	var lastNext *levels.Level

	for _, operation := range operations {
		switch operation.Kind {
		case OpPlaceTile:
			var payload TilePayload
			if err := decodeStrict(operation.Payload, &payload); err != nil {
				return nil, nil, rejection("invalid_arguments", fmt.Sprintf("operation %q: %v", operation.ID, err)), nil
			}
			if w.allowedTileKinds[payload.Kind] == false {
				return nil, nil, rejection("forbidden_type", fmt.Sprintf("tile kind %q is not allowed", payload.Kind)), nil
			}
			if rejectionValue := validateTilePayload(authority, payload); rejectionValue != nil {
				return nil, nil, rejectionValue, nil
			}
			nextSequence++
			handle := w.nextHandle(nextSequence)
			object := ownedObject{
				Handle: handle, OperationID: operation.ID, Kind: OpPlaceTile, Type: payload.Kind,
				Position: payload.Position, Rotation: payload.Rotation, Owner: principal.ID,
				Transaction: fmt.Sprintf("%s-%d-%d", principal.ID, revision, nextSequence),
			}
			if rejectionValue := w.validateAddition(principal, authority, nextOverlay, nextStyles, object, nextOrder); rejectionValue != nil {
				return nil, nil, rejectionValue, nil
			}
			nextOverlay[handle] = object
			nextOrder = append(nextOrder, handle)
			applied = append(applied, harness.Applied{OperationID: operation.ID, Object: handle, Kind: operation.Kind})
		case OpCreateEntity:
			var payload EntityPayload
			if err := decodeStrict(operation.Payload, &payload); err != nil {
				return nil, nil, rejection("invalid_arguments", fmt.Sprintf("operation %q: %v", operation.ID, err)), nil
			}
			if payload.Type != "showcase" {
				return nil, nil, rejection("forbidden_type", fmt.Sprintf("entity type %q is not creatable; active actors and gameplay objects are excluded", payload.Type)), nil
			}
			if levels.ValidShowcaseKind(payload.Kind) == false || levels.ValidShowcaseState(payload.Kind, payload.State) == false {
				return nil, nil, rejection("invalid_arguments", "showcase kind or state is invalid"), nil
			}
			if rejectionValue := validateEntityPayload(authority, payload); rejectionValue != nil {
				return nil, nil, rejectionValue, nil
			}
			nextSequence++
			handle := w.nextHandle(nextSequence)
			object := ownedObject{
				Handle: handle, OperationID: operation.ID, Kind: OpCreateEntity, Type: "showcase",
				Position: payload.Position, Rotation: payload.Rotation, ShowcaseKind: payload.Kind,
				ShowcaseState: payload.State, Owner: principal.ID,
				Transaction: fmt.Sprintf("%s-%d-%d", principal.ID, revision, nextSequence),
			}
			if rejectionValue := w.validateAddition(principal, authority, nextOverlay, nextStyles, object, nextOrder); rejectionValue != nil {
				return nil, nil, rejectionValue, nil
			}
			nextOverlay[handle] = object
			nextOrder = append(nextOrder, handle)
			applied = append(applied, harness.Applied{OperationID: operation.ID, Object: handle, Kind: operation.Kind})
		case OpSpawnItem:
			var payload ItemPayload
			if err := decodeStrict(operation.Payload, &payload); err != nil {
				return nil, nil, rejection("invalid_arguments", fmt.Sprintf("operation %q: %v", operation.ID, err)), nil
			}
			if w.allowedItems[payload.Item] == false {
				return nil, nil, rejection("forbidden_type", fmt.Sprintf("item %q is not allowed", payload.Item)), nil
			}
			if rejectionValue := validateItemPayload(authority, payload); rejectionValue != nil {
				return nil, nil, rejectionValue, nil
			}
			nextSequence++
			handle := w.nextHandle(nextSequence)
			object := ownedObject{
				Handle: handle, OperationID: operation.ID, Kind: OpSpawnItem, Type: "pickup",
				Position: payload.Position, Item: payload.Item, Owner: principal.ID,
				Transaction: fmt.Sprintf("%s-%d-%d", principal.ID, revision, nextSequence),
			}
			if rejectionValue := w.validateAddition(principal, authority, nextOverlay, nextStyles, object, nextOrder); rejectionValue != nil {
				return nil, nil, rejectionValue, nil
			}
			nextOverlay[handle] = object
			nextOrder = append(nextOrder, handle)
			applied = append(applied, harness.Applied{OperationID: operation.ID, Object: handle, Kind: operation.Kind})
		case OpSetStyle:
			var payload StylePayload
			if err := decodeStrict(operation.Payload, &payload); err != nil {
				return nil, nil, rejection("invalid_arguments", fmt.Sprintf("operation %q: %v", operation.ID, err)), nil
			}
			if w.allowedStyles[payload.Style] == false {
				return nil, nil, rejection("forbidden_type", fmt.Sprintf("style %q is not allowed", payload.Style)), nil
			}
			if rejectionValue := w.validateStyleTarget(authority, nextOverlay, operation.Target); rejectionValue != nil {
				return nil, nil, rejectionValue, nil
			}
			nextStyles[operation.Target] = payload.Style
			applied = append(applied, harness.Applied{OperationID: operation.ID, Object: operation.Target, Kind: operation.Kind})
		case OpRemoveOwned:
			object, exists := nextOverlay[operation.Target]
			if exists == false || strings.HasPrefix(operation.Target, "hx_") == false {
				return nil, nil, rejection("not_owned", fmt.Sprintf("object %q is not harness-created and cannot be removed", operation.Target)), nil
			}
			if object.Owner != principal.ID {
				return nil, nil, rejection("not_owned", fmt.Sprintf("object %q belongs to another principal", operation.Target)), nil
			}
			if authority.Region != nil && authority.Region.Contains(object.Position) == false {
				return nil, nil, rejection("outside_region", "object is outside the permitted region"), nil
			}
			if actorOverlapsCube(w.config.Occupancy(), object.Position) || actorStandsOnCube(w.config.Occupancy(), object.Position) {
				return nil, nil, rejection("actor_occupied", "an actor overlaps or is supported by the object being removed"), nil
			}
			delete(nextOverlay, operation.Target)
			delete(nextStyles, operation.Target)
			nextOrder = removeString(nextOrder, operation.Target)
			applied = append(applied, harness.Applied{OperationID: operation.ID, Object: operation.Target, Kind: operation.Kind})
		default:
			return nil, nil, rejection("forbidden_operation", fmt.Sprintf("operation kind %q is not supported", operation.Kind)), nil
		}
	}

	nextLevel, err := w.buildEffective(nextOverlay, nextOrder, nextStyles)
	if err != nil {
		return nil, nil, rejection("invalid_world", err.Error()), nil
	}
	if err := nextLevel.Validate(nil, levels.BuiltinRegistry()); err != nil {
		return nil, nil, rejection("invalid_world", err.Error()), nil
	}
	if rejectionValue := w.validateSafety(authority, nextLevel, nextOverlay); rejectionValue != nil {
		return nil, nil, rejectionValue, nil
	}
	lastNext = nextLevel

	commit := func() (harness.CommitResult, error) {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.revision != revision {
			return harness.CommitResult{}, fmt.Errorf("stale revision at commit")
		}
		if w.config.Apply != nil {
			if err := w.config.Apply(w.current, lastNext); err != nil {
				return harness.CommitResult{}, err
			}
		}
		w.overlay = nextOverlay
		w.order = nextOrder
		w.styleOverrides = nextStyles
		w.sequence = nextSequence
		w.current = lastNext
		w.revision++
		return harness.CommitResult{Revision: w.revision, Applied: applied}, nil
	}
	abort := func() {}
	return commit, abort, nil, nil
}

func (w *World) nextHandle(sequence uint64) string {
	return fmt.Sprintf("hx_%06d", sequence)
}

func removeString(values []string, target string) []string {
	out := values[:0]
	for _, value := range values {
		if value != target {
			out = append(out, value)
		}
	}
	return out
}

func validateTilePayload(authority Authority, payload TilePayload) *harness.Rejection {
	position, ok := gridCellFrom(payload.Position)
	if ok == false {
		return rejection("invalid_placement", "tile position must be on the 1 m grid")
	}
	for _, angle := range payload.Rotation {
		if math.IsNaN(float64(angle)) || math.IsInf(float64(angle), 0) {
			return rejection("invalid_placement", "tile rotation is not finite")
		}
	}
	if payload.Rotation[0] != 0 || payload.Rotation[2] != 0 {
		return rejection("invalid_placement", "tiles only accept yaw rotation")
	}
	yaw := int(math.Round(float64(payload.Rotation[1])))
	if math.Abs(float64(payload.Rotation[1])-float64(yaw)) > 0.001 || yaw%90 != 0 {
		return rejection("invalid_placement", "tile yaw must be a multiple of 90 degrees")
	}
	if payload.Position[1] < -64 || payload.Position[1] > 256 {
		return rejection("invalid_placement", "tile height is outside the supported range")
	}
	center := levels.Vec3{float32(position.X) + 0.5, float32(position.Y) + 0.5, float32(position.Z) + 0.5}
	if authority.Region != nil && authority.Region.Contains(center) == false {
		return rejection("outside_region", fmt.Sprintf("tile %v is outside the permitted build region", payload.Position))
	}
	return nil
}

func validateEntityPayload(authority Authority, payload EntityPayload) *harness.Rejection {
	if _, ok := gridCellFrom(payload.Position); ok == false {
		return rejection("invalid_placement", "entity position must be on the 1 m grid")
	}
	if authority.Region != nil && authority.Region.Contains(payload.Position) == false {
		return rejection("outside_region", "entity is outside the permitted build region")
	}
	for _, angle := range payload.Rotation {
		if math.IsNaN(float64(angle)) || math.IsInf(float64(angle), 0) {
			return rejection("invalid_placement", "entity rotation is not finite")
		}
	}
	return nil
}

func validateItemPayload(authority Authority, payload ItemPayload) *harness.Rejection {
	if _, ok := gridCellFrom(payload.Position); ok == false {
		return rejection("invalid_placement", "item position must be on the 1 m grid")
	}
	if authority.Region != nil && authority.Region.Contains(payload.Position) == false {
		return rejection("outside_region", "item is outside the permitted build region")
	}
	return nil
}

func (w *World) validateStyleTarget(authority Authority, overlay map[string]ownedObject, target string) *harness.Rejection {
	if target == "" {
		return rejection("invalid_target", "set_style requires a target handle")
	}
	if object, exists := overlay[target]; exists {
		if authority.Region != nil && authority.Region.Contains(object.Position) == false {
			return rejection("outside_region", "target is outside the permitted region")
		}
		return nil
	}
	if strings.HasPrefix(target, "hx_") {
		return rejection("not_found", fmt.Sprintf("handle %q does not exist", target))
	}
	view, found := w.baseViewForHandle(target)
	if found == false {
		return rejection("not_found", fmt.Sprintf("handle %q does not exist", target))
	}
	if authority.Region != nil && authority.Region.Contains(view.Position) == false {
		return rejection("outside_region", "target is outside the permitted region")
	}
	if containsString(view.Kinds, "actor") || containsString(view.Kinds, "item") || containsString(view.Kinds, "door") {
		return rejection("protected_object", "styles cannot be applied to actors, pickups, or doors")
	}
	return nil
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
	if owned >= budget.MaxOwned {
		return rejection("budget_exhausted", fmt.Sprintf("object budget reached (%d)", budget.MaxOwned))
	}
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

	nextLevel, err := w.buildEffective(overlay, order, styles)
	if err != nil {
		return rejection("invalid_world", err.Error())
	}
	cell, _ := gridCellFrom(object.Position)
	// No additions may occupy a half-space already used by an authored tile or
	// another overlay solid. Items and showcase entities must stand on support.
	for _, tile := range nextLevel.Tiles {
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
	for _, entity := range nextLevel.Entities {
		other, ok := gridCellFrom(entity.Transform.Position)
		if ok && other == cell {
			return rejection("cell_occupied", fmt.Sprintf("cell %v already contains entity %q", object.Position, entity.ID))
		}
	}
	protected := protectedFootprints(w.base)
	switch object.Kind {
	case OpPlaceTile:
		if protected[cell] {
			return rejection("protected_area", fmt.Sprintf("cell %v overlaps an authored object or its clearance", object.Position))
		}
		if solidKind(object.Type) && actorOverlapsCube(w.config.Occupancy(), object.Position) {
			return rejection("actor_occupied", "an actor occupies the placement cell")
		}
	case OpSpawnItem, OpCreateEntity:
		if protected[cell] {
			return rejection("protected_area", fmt.Sprintf("cell %v overlaps an authored object or its clearance", object.Position))
		}
		if hasSupportIn(nextLevel, object.Position) == false {
			return rejection("no_support", "collectibles and props must have a solid tile directly below them")
		}
		if actorOverlapsCube(w.config.Occupancy(), object.Position) {
			return rejection("actor_occupied", "an actor occupies the placement cell")
		}
	}
	return nil
}

func hasSupportIn(level *levels.Level, position levels.Vec3) bool {
	cell, ok := gridCellFrom(position)
	if ok == false {
		return false
	}
	target := gridCell{cell.X, cell.Y - 1, cell.Z}
	for _, tile := range level.Tiles {
		existing, valid := gridCellFrom(tile.Position)
		if valid && existing == target && solidKind(tile.Kind) {
			return true
		}
	}
	return false
}

func protectedFootprints(level *levels.Level) map[gridCell]bool {
	protected := make(map[gridCell]bool)
	for _, tile := range level.Tiles {
		if cell, ok := gridCellFrom(tile.Position); ok {
			// The occupied cell itself is immutable. Empty space above a floor
			// remains available for added walls and props.
			protected[cell] = true
		}
	}
	for _, entity := range level.Entities {
		cell, ok := gridCellFrom(entity.Transform.Position)
		if ok == false {
			continue
		}
		radius := 1
		switch entity.Type {
		case "key_door", "transport_door", "sublevel_door", "exit", "level_exit", "elevator", "switch":
			radius = 2
		}
		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				for dy := -1; dy <= 3; dy++ {
					protected[gridCell{cell.X + dx, cell.Y + dy, cell.Z + dz}] = true
				}
			}
		}
	}
	return protected
}

func actorOverlapsCube(actors []ActorView, position levels.Vec3) bool {
	cell, _ := gridCellFrom(position)
	minX, maxX := float32(cell.X), float32(cell.X+1)
	minY, maxY := float32(cell.Y), float32(cell.Y+1)
	minZ, maxZ := float32(cell.Z), float32(cell.Z+1)
	for _, actor := range actors {
		radius := actor.Radius
		if radius <= 0 {
			radius = 0.3
		}
		height := actor.Height
		if height <= 0 {
			height = 1.6
		}
		pos := actor.Position
		if pos[0]+radius <= minX || pos[0]-radius >= maxX || pos[2]+radius <= minZ || pos[2]-radius >= maxZ {
			continue
		}
		if pos[1]+height <= minY || pos[1] >= maxY {
			continue
		}
		return true
	}
	return false
}

func actorStandsOnCube(actors []ActorView, position levels.Vec3) bool {
	cell, _ := gridCellFrom(position)
	top := float32(cell.Y + 1)
	for _, actor := range actors {
		radius := actor.Radius
		if radius <= 0 {
			radius = 0.3
		}
		pos := actor.Position
		if pos[1] < top-0.12 || pos[1] > top+0.12 {
			continue
		}
		if pos[0]+radius <= float32(cell.X) || pos[0]-radius >= float32(cell.X+1) {
			continue
		}
		if pos[2]+radius <= float32(cell.Z) || pos[2]-radius >= float32(cell.Z+1) {
			continue
		}
		return true
	}
	return false
}

func (w *World) validateSafety(authority Authority, next *levels.Level, overlay map[string]ownedObject) *harness.Rejection {
	// Removal must not pull support from under an actor or leave an actor inside
	// something that disappeared. Additions are checked against occupancy above.
	actors := w.config.Occupancy()
	for _, actor := range actors {
		if actorOverlapsCube([]ActorView{actor}, actor.Position) {
			// Defensive only; an actor always overlaps its own cube center.
		}
	}
	// Preserve every previously connected pair of authored landmarks and live
	// actors. Additions may create new connections, but may not cut old ones.
	baseGraph := buildTileGraph(w.base, nil)
	nextGraph := buildTileGraph(next, nil)
	baseAnchors := anchorPositions(w.base)
	for _, actor := range actors {
		baseAnchors = append(baseAnchors, actor.Position)
	}
	baseComponents := baseGraph.components()
	nextComponents := nextGraph.components()
	groups := make(map[int][]footNode)
	for _, position := range baseAnchors {
		node, ok := baseGraph.nearestNode(position)
		if ok == false {
			continue
		}
		component := baseComponents[node]
		groups[component] = append(groups[component], node)
	}
	for _, nodes := range groups {
		if len(nodes) < 2 {
			continue
		}
		required := -1
		for _, node := range nodes {
			position := levels.Vec3{float32(node.X), float32(node.Y), float32(node.Z)}
			nextNode, ok := nextGraph.nearestNode(position)
			if ok == false {
				// The anchor itself may be inside a new wall; reject because this
				// would destroy an existing landmark's local access.
				return rejection("connectivity_broken", fmt.Sprintf("authored or actor position %v lost walkable access", node))
			}
			component := nextComponents[nextNode]
			if required == -1 {
				required = component
			} else if component != required {
				return rejection("connectivity_broken", "edit would disconnect previously reachable authored landmarks or actors")
			}
		}
	}
	return nil
}

func anchorPositions(level *levels.Level) []levels.Vec3 {
	anchors := make([]levels.Vec3, 0, 1+len(level.Entities))
	anchors = append(anchors, level.Spawn.Position)
	for _, entity := range level.Entities {
		anchors = append(anchors, entity.Transform.Position)
	}
	return anchors
}

// views returns scoped public views of authored and overlay objects.
func (w *World) views(authority Authority) []EntityView {
	out := make([]EntityView, 0, len(w.current.Tiles)+len(w.current.Entities))
	for _, tile := range w.base.Tiles {
		view := EntityView{
			Handle: "base/tile/" + tile.ID, ID: tile.ID, Source: "base",
			Kinds: []string{"tile", "tile:" + tile.Kind}, Type: tile.Kind,
			Position: tile.Position, Rotation: tile.Rotation, Protected: true,
			Style: w.base.Style,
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
		typeName := object.Type
		switch object.Kind {
		case OpPlaceTile:
			kinds = []string{"tile", "tile:" + object.Type}
			typeName = object.Type
		case OpSpawnItem:
			kinds = []string{"entity", "item", "item:" + object.Item}
			typeName = object.Item
		case OpCreateEntity:
			kinds = []string{"entity", "showcase"}
			typeName = "showcase:" + object.ShowcaseKind
		}
		if authority.Region != nil && authority.Region.Contains(object.Position) == false {
			continue
		}
		style := w.styleOverrides[handle]
		out = append(out, EntityView{
			Handle: handle, ID: handle, Source: "harness", Kinds: kinds, Type: typeName,
			Position: object.Position, Rotation: object.Rotation, Owned: true,
			Owner: string(object.Owner), Style: style,
		})
	}
	// Base style overrides are reflected in discovery without rewriting base.
	for index := range out {
		if out[index].Source == "base" {
			if style, ok := w.styleOverrides[out[index].Handle]; ok {
				out[index].Style = style
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source < out[j].Source
		}
		return out[i].ID < out[j].ID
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
				if kinds[kind] {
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

func entityCategory(entityType string) string {
	switch entityType {
	case "pickup":
		return "item"
	case "key_door", "transport_door", "sublevel_door", "exit", "level_exit":
		return "door"
	case "showcase":
		return "decor"
	case "keen_spawn", "yorp_spawn", "garg_spawn", "robot_spawn", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn", "vorticon_spawn":
		return "spawn"
	}
	return "gameplay"
}
