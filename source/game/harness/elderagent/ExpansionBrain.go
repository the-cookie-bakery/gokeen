package elderagent

import maths "gokeen/engine/mathematics"
import gameharness "gokeen/game/harness"
import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "fmt"
import "math"

// ExpansionBrain repeatedly grows the level around the Elder:
//   - plans and commits new bridge segments with mixed floor/platform tiles,
//     then walks the Elder to their far end;
//   - builds isolated 2x2 landing platforms 2-3 cells away across a gap and
//     asks the Elder to jump to them;
//   - adds occasional wall/cover/high decorative tile variants beside the
//     current area.
//
// The brain never mutates the world directly. Rejected proposals are harmless
// and retried after a short delay.
type ExpansionBrain struct {
	seed       int64
	interval   float32
	nextAt     float32
	counter    int
	lastCtx    ActorContext
	pending    requestKind
	lastReject string
}

// NewExpansionBrain constructs a deterministic expanding world brain.
func NewExpansionBrain(config ExpansionConfig) *ExpansionBrain {

	if config.Interval <= 0 {
		config.Interval = 5.0
	}
	return &ExpansionBrain{seed: config.Seed, interval: config.Interval, nextAt: -1}

}

// LastRejection returns the most recent harness rejection code.
func (b *ExpansionBrain) LastRejection() string { return b.lastReject }

// Next implements Brain.
func (b *ExpansionBrain) Next(service *harness.Service, principal harness.Principal, context ActorContext) (WriteRequest, error) {

	b.lastCtx = context
	if (context.HasGoal) == false && context.Grounded == true {

		if b.nextAt < 0 || context.Time >= b.nextAt {

			start := [3]int{
				int(math.Round(float64(context.Position.X))),
				int(math.Round(float64(context.Position.Y))),
				int(math.Round(float64(context.Position.Z))),
			}
			action := b.counter % 5
			b.counter++
			directions := expansionDirections(b.seed, b.counter)
			switch action {

			case 0, 4:
				if request, ok := b.planBridge(service, principal, start, directionAt(directions, 0)); ok == true {

					b.pending = requestBridge
					return request, nil

				}
				if request, ok := b.planJumpIsland(service, principal, start, context.Position, directionAt(directions, 0)); ok == true {

					b.pending = requestIsland
					return request, nil

				}

			case 1:
				for index := 0; index < len(directions); index++ {
					if request, ok := b.planJumpIsland(service, principal, start, context.Position, directionAt(directions, index)); ok == true {

						b.pending = requestIsland
						return request, nil

					}
				}

			case 2:
				for index := 0; index < len(directions); index++ {
					if request, ok := b.planStairs(service, principal, start, directionAt(directions, index)); ok == true {

						b.pending = requestBridge
						return request, nil

					}
				}

			case 3:
				for index := 0; index < len(directions); index++ {
					if request, ok := b.planDecoration(service, principal, start, directionAt(directions, index)); ok == true {

						b.pending = requestDecorate
						return request, nil

					}
				}

			}
			b.pending = requestUnknown
			b.nextAt = context.Time + 2.0
			return WriteRequest{}, ErrNotReady

		} else {
			return WriteRequest{}, ErrNotReady

		}
	} else {
		return WriteRequest{}, ErrNotReady
	}

}

// Result implements Brain.
func (b *ExpansionBrain) Result(_ WriteRequest, result harness.Result) {

	if result.OK == true {

		b.lastReject = ""
		b.nextAt = b.lastCtx.Time + b.interval
		return

	}
	if result.Rejection != nil {
		b.lastReject = result.Rejection.Code
	}
	b.nextAt = b.lastCtx.Time + 2.0

}

func (b *ExpansionBrain) planBridge(service *harness.Service, principal harness.Principal, start [3]int, dir [2]int) (WriteRequest, bool) {

	from := levels.Vec3{float32(start[0]), float32(start[1]), float32(start[2])}
	target := levels.Vec3{float32(start[0] + dir[0]*4), float32(start[1]), float32(start[2] + dir[1]*4)}
	args, _ := json.Marshal(gameharness.FindPathArgs{From: from, To: &target, Mode: "build", MaxPlacements: 12})
	read := service.Invoke(principal, harness.Call{Tool: gameharness.ToolFindPath, Args: args})

	if read.OK == true {

		plan, ok := read.Data.(gameharness.PathResult)

		if (ok == true && plan.Found == true) && len(plan.Placements) != 0 {

			operations := make([]harness.Operation, 0, len(plan.Placements))
			for index, placement := range plan.Placements {

				kind := "floor"
				if (index+b.counter+int(b.seed))%3 == 1 {
					kind = "platform"
				}
				payload, _ := json.Marshal(gameharness.TilePayload{Kind: kind, Position: placement.Position, Rotation: placement.Rotation})
				operations = append(operations, harness.Operation{
					ID: fmt.Sprintf("expand-bridge-%d-%02d", b.counter, index), Kind: gameharness.OpPlaceTile, Payload: payload,
				})

			}
			waypoint := maths.V3(target[0], target[1], target[2])

			return WriteRequest{Tool: gameharness.ToolPlaceTiles, Operations: operations, Waypoint: &waypoint}, true

		} else {
			return WriteRequest{}, false

		}

	} else {
		return WriteRequest{}, false
	}

}

func (b *ExpansionBrain) planJumpIsland(service *harness.Service, principal harness.Principal, start [3]int, origin maths.Vec3, dir [2]int) (WriteRequest, bool) {
	// Compute the landing node from the continuous character position, not the
	// rounded grid corner. On a centred 1x1 tile the corner sits half a cell
	// away, which previously turned a 2.5-cell jump into an unreachable 3.5.
	target := [3]int{
		int(math.Round(float64(origin.X) + float64(dir[0])*2.5)),
		start[1],
		int(math.Round(float64(origin.Z) + float64(dir[1])*2.5)),
	}
	distance := math.Hypot(float64(target[0])-float64(origin.X), float64(target[2])-float64(origin.Z))

	if distance >= 2.0 && distance <= 3.15 {

		size := 2 + int((uint64(b.seed)+uint64(b.counter))%3)
		near := levels.Vec3{float32(target[0]), float32(target[1]), float32(target[2])}
		query, _ := json.Marshal(gameharness.FindEntitiesArgs{Near: &gameharness.NearFilter{Position: near, Radius: 6}, Kinds: []string{"tile"}, Limit: 160})
		read := service.Invoke(principal, harness.Call{Tool: gameharness.ToolFindEntities, Args: query})

		if read.OK == true {

			views, _ := read.Data.([]gameharness.EntityView)
			occupied := make(map[[3]int]bool, len(views))
			for _, view := range views {

				cell := [3]int{int(math.Round(float64(view.Position[0]))), int(math.Round(float64(view.Position[1]))), int(math.Round(float64(view.Position[2])))}
				occupied[cell] = true

			}
			support_y := start[1] - 1
			cells := islandCells(target[0], target[2], support_y, size)
			for _, cell := range cells {
				if occupied[cell] == true {
					return WriteRequest{}, false
				}
			}
			// At least one intermediate column must lack the core four-cell footprint;
			// otherwise this is an ordinary extension rather than a jump gap.
			footprint := func(node_x, node_z int) [][3]int {
				return [][3]int{
					{node_x - 1, support_y, node_z - 1}, {node_x, support_y, node_z - 1},
					{node_x - 1, support_y, node_z}, {node_x, support_y, node_z},
				}
			}
			has_gap := false
			for step := 1; step <= 2; step++ {

				node_x, node_z := start[0]+dir[0]*step, start[2]+dir[1]*step
				supported := 0
				for _, cell := range footprint(node_x, node_z) {
					if occupied[cell] == true {
						supported++
					}
				}
				if supported < 4 {

					has_gap = true
					break

				}

			}

			if has_gap == true {

				operations := make([]harness.Operation, 0, len(cells))
				for index, cell := range cells {

					kind := "floor"
					if (index+b.counter+int(b.seed))%4 == 2 {
						kind = "platform"
					}
					payload, _ := json.Marshal(gameharness.TilePayload{Kind: kind, Position: levels.Vec3{float32(cell[0]), float32(cell[1]), float32(cell[2])}})
					operations = append(operations, harness.Operation{
						ID: fmt.Sprintf("expand-island-%d-%d", b.counter, index), Kind: gameharness.OpPlaceTile, Payload: payload,
					})

				}
				waypoint := maths.V3(float32(target[0]), float32(target[1]), float32(target[2]))

				return WriteRequest{Tool: gameharness.ToolPlaceTiles, Operations: operations, Waypoint: &waypoint}, true

			} else {
				return WriteRequest{}, false

			}

		} else {
			return WriteRequest{}, false

		}

	} else {
		return WriteRequest{}, false
	}

}

func (b *ExpansionBrain) planDecoration(service *harness.Service, principal harness.Principal, start [3]int, dir [2]int) (WriteRequest, bool) {

	side := [2]int{-dir[1], dir[0]}
	cell := [3]int{start[0] + dir[0]*2 + side[0], start[1], start[2] + dir[1]*2 + side[1]}
	center := levels.Vec3{float32(cell[0]), float32(cell[1]), float32(cell[2])}
	query, _ := json.Marshal(gameharness.FindEntitiesArgs{Near: &gameharness.NearFilter{Position: center, Radius: 1.2}, Limit: 12})
	read := service.Invoke(principal, harness.Call{Tool: gameharness.ToolFindEntities, Args: query})

	if read.OK == true {

		views, _ := read.Data.([]gameharness.EntityView)
		for _, view := range views {

			existing := [3]int{int(math.Round(float64(view.Position[0]))), int(math.Round(float64(view.Position[1]))), int(math.Round(float64(view.Position[2])))}
			if existing == cell {
				return WriteRequest{}, false
			}

		}
		kind := b.decorationKind()
		payload, _ := json.Marshal(gameharness.TilePayload{Kind: kind, Position: center})
		return WriteRequest{Tool: gameharness.ToolPlaceTiles, Operations: []harness.Operation{{
			ID: fmt.Sprintf("expand-decor-%d", b.counter), Kind: gameharness.OpPlaceTile, Payload: payload,
		}}}, true

	} else {
		return WriteRequest{}, false
	}

}

// planStairs builds a three-tread staircase rising one metre per cell along a
// cardinal direction. Each tread is a 2x2 solid footprint so a capsule centred
// on the grid corner has full support. The returned waypoint is the top tread;
// the Elder climbs it as a series of short upward jumps.
func (b *ExpansionBrain) planStairs(service *harness.Service, principal harness.Principal, start [3]int, dir [2]int) (WriteRequest, bool) {

	near := levels.Vec3{float32(start[0] + dir[0]*2), float32(start[1] + 1), float32(start[2] + dir[1]*2)}
	query, _ := json.Marshal(gameharness.FindEntitiesArgs{Near: &gameharness.NearFilter{Position: near, Radius: 6}, Kinds: []string{"tile"}, Limit: 200})
	read := service.Invoke(principal, harness.Call{Tool: gameharness.ToolFindEntities, Args: query})

	if read.OK == true {

		views, _ := read.Data.([]gameharness.EntityView)
		occupied := make(map[[3]int]bool, len(views))
		for _, view := range views {

			cell := [3]int{int(math.Round(float64(view.Position[0]))), int(math.Round(float64(view.Position[1]))), int(math.Round(float64(view.Position[2])))}
			occupied[cell] = true

		}
		for step := 1; step <= 3; step++ {

			node_x, node_z := start[0]+dir[0]*step, start[2]+dir[1]*step
			cell_y := start[1] + step - 1
			for _, cell := range [][3]int{{node_x - 1, cell_y, node_z - 1}, {node_x, cell_y, node_z - 1}, {node_x - 1, cell_y, node_z}, {node_x, cell_y, node_z}} {
				if occupied[cell] == true {
					return WriteRequest{}, false
				}
			}

		}
		var operations []harness.Operation
		for step := 1; step <= 3; step++ {
			// Step 1 is two cells from the starting corner so its 2x2 support
			// block starts beyond the Elder's capsule instead of overlapping him.
			node_x := start[0] + dir[0]*(step+1)
			node_z := start[2] + dir[1]*(step+1)
			cell_y := start[1] + step - 1
			kind := "floor"
			if step == 2 {
				kind = "platform"
			} else if step == 3 {
				kind = "high"
			}
			cells := [][2]int{{node_x - 1, node_z - 1}, {node_x, node_z - 1}, {node_x - 1, node_z}, {node_x, node_z}}
			for index, cell := range cells {

				payload, _ := json.Marshal(gameharness.TilePayload{Kind: kind, Position: levels.Vec3{float32(cell[0]), float32(cell_y), float32(cell[1])}})
				operations = append(operations, harness.Operation{
					ID: fmt.Sprintf("expand-stair-%d-%d-%d", b.counter, step, index), Kind: gameharness.OpPlaceTile, Payload: payload,
				})

			}

		}
		target := maths.V3(float32(start[0]+dir[0]*4), float32(start[1]+3), float32(start[2]+dir[1]*4))

		return WriteRequest{Tool: gameharness.ToolPlaceTiles, Operations: operations, Waypoint: &target}, true

	} else {
		return WriteRequest{}, false
	}

}

// decorationKind selects mostly ground tiles; wall-like variants (high, cover,
// wall, tunnel) are individually and collectively less frequent.
func (b *ExpansionBrain) decorationKind() string {

	total := 0
	for _, entry := range decorationTileWeights {
		total += entry.weight
	}
	roll := int((uint64(b.seed)*17 + uint64(b.counter)*11 + 5) % uint64(total))
	for _, entry := range decorationTileWeights {

		if roll >= entry.weight {
			roll -= entry.weight
		} else {
			return entry.kind
		}

	}
	return "floor"

}
