package elderagent

import gameharness "gokeen/game/harness"
import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "fmt"

// ScriptedBrain is a deterministic decision source that still acts only through
// the public harness reads and write requests handled by Agent.
type ScriptedBrain struct {
	config       ScriptedConfig
	stage        int
	placements   []gameharness.Placement
	itemPosition levels.Vec3
	hasItem      bool
	lastReject   string
	nextAt       float32
	hasClock     bool
	lastTime     float32
}

// NewScriptedBrain applies safe defaults for the test scenario.
func NewScriptedBrain(config ScriptedConfig) *ScriptedBrain {

	if config.Item == "" {
		config.Item = "pizza"
	}
	if config.ShowcaseKind == "" {
		config.ShowcaseKind = "yorp"
	}
	if config.ShowcaseState == "" {
		config.ShowcaseState = "idle"
	}
	if config.MaxPlacements <= 0 {
		config.MaxPlacements = 16
	}
	if config.ActionDelay <= 0 {
		config.ActionDelay = 1.5
	}
	return &ScriptedBrain{config: config}

}

// LastRejection returns the most recent rejection code, if any.
func (b *ScriptedBrain) LastRejection() string { return b.lastReject }

// ItemPosition returns the computed pickup position after the bridge plan has
// been observed. Tests use it to walk Keen onto the conjured pickup.
func (b *ScriptedBrain) ItemPosition() (levels.Vec3, bool) {
	return b.itemPosition, b.hasItem
}

// RenderItem returns the configured conjurable item.
func (b *ScriptedBrain) Item() string { return b.config.Item }

// Next implements Brain.
func (b *ScriptedBrain) Next(service *harness.Service, principal harness.Principal, context ActorContext) (WriteRequest, error) {

	b.lastTime = context.Time
	if b.hasClock == false {

		b.hasClock = true
		b.nextAt = context.Time + b.config.ActionDelay

	}
	if context.Time >= b.nextAt {
		switch b.stage {

		case 0:
			args, _ := json.Marshal(gameharness.FindPathArgs{
				From: b.config.From, To: &b.config.To, Mode: "build", MaxPlacements: b.config.MaxPlacements,
			})
			read := service.Invoke(principal, harness.Call{Tool: gameharness.ToolFindPath, Args: args})
			if read.OK == false {

				if read.Rejection != nil {

					b.lastReject = read.Rejection.Code
					return WriteRequest{}, fmt.Errorf("elderagent.ScriptedBrain: Scripted bridge read rejected: %s", read.Rejection.Message)

				}
				return WriteRequest{}, fmt.Errorf("elderagent.ScriptedBrain: Scripted bridge read failed")

			}
			plan, ok := read.Data.(gameharness.PathResult)
			if (ok == true && plan.Found == true) && len(plan.Placements) != 0 {

				b.placements = append([]gameharness.Placement(nil), plan.Placements...)
				chosen := b.placements[0]
				for _, placement := range b.placements {
					if placement.Position[2] == b.config.To[2] {

						chosen = placement
						break

					}
				}
				b.itemPosition = levels.Vec3{chosen.Position[0], chosen.Position[1] + 1, chosen.Position[2]}
				b.hasItem = true
				operations := make([]harness.Operation, 0, len(b.placements))
				for index, placement := range b.placements {

					payload, _ := json.Marshal(gameharness.TilePayload{Kind: placement.Kind, Position: placement.Position, Rotation: placement.Rotation})
					operations = append(operations, harness.Operation{
						ID: fmt.Sprintf("elder-bridge-%02d", index), Kind: gameharness.OpPlaceTile, Payload: payload,
					})

				}
				return WriteRequest{Tool: gameharness.ToolPlaceTiles, Operations: operations}, nil

			} else {
				return WriteRequest{}, fmt.Errorf("elderagent.ScriptedBrain: Scripted bridge plan has no placements")
			}

		case 1:
			payload, _ := json.Marshal(gameharness.ItemPayload{Item: b.config.Item, Position: b.itemPosition})
			return WriteRequest{Tool: gameharness.ToolSpawnItems, Operations: []harness.Operation{{
				ID: "elder-conjure-item", Kind: gameharness.OpSpawnItem, Payload: payload,
			}}}, nil

		case 2:
			payload, _ := json.Marshal(gameharness.EntityPayload{
				Type: "showcase", Position: b.config.EntityPosition,
				Kind: b.config.ShowcaseKind, State: b.config.ShowcaseState,
			})
			return WriteRequest{Tool: gameharness.ToolCreateEntities, Operations: []harness.Operation{{
				ID: "elder-create-showcase", Kind: gameharness.OpCreateEntity, Payload: payload,
			}}}, nil

		default:
			return WriteRequest{}, ErrBrainDone

		}
	} else {
		return WriteRequest{}, ErrNotReady
	}

}

// Result implements Brain. Rejected stages remain active for a later retry;
// accepted stages advance exactly once.
func (b *ScriptedBrain) Result(_ WriteRequest, result harness.Result) {

	if result.OK == true {

		b.stage++
		b.lastReject = ""
		b.nextAt = b.lastTime + b.config.ActionDelay
		return

	}
	if result.Rejection != nil {
		b.lastReject = result.Rejection.Code
	}

}
