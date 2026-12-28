package testdriver

import gameharness "gokeen/game/harness"
import "gokeen/harness"
import "encoding/json"
import "fmt"
import "math/rand"

// Driver is not safe for concurrent use.
type Driver struct {
	config Config
	random *rand.Rand
}

// New constructs a deterministic driver.
func New(config Config) (*Driver, error) {

	if config.Service != nil {

		if config.Radius <= 0 {
			config.Radius = 2
		}
		return &Driver{config: config, random: rand.New(rand.NewSource(config.Seed))}, nil

	} else {
		return nil, fmt.Errorf("testdriver.New: Nil service")
	}

}

// Step performs exactly one tool invocation using the current revision.
func (d *Driver) Step() StepReport {

	revision := d.config.Service.Revision()
	kind := StepSpawnItem
	if d.config.Stress == true {

		kinds := []StepKind{StepSpawnItem, StepPlaceTile, StepPlaceTile, StepBuildPath, StepCreateProp, StepSetStyle, StepRemoveOwned, StepForbidden}
		kind = kinds[d.random.Intn(len(kinds))]

	}
	switch kind {

	case StepSpawnItem:
		items := []string{"pizza", "battery", "soda", "chocolate", "teddy"}
		position := d.randomFootPosition()
		// Conjured pickups need existing support at the foot cell's floor below.
		args := writeArgs(revision, gameharness.OpSpawnItem, "", map[string]any{"item": items[d.random.Intn(len(items))], "position": position})
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolSpawnItems, args)}

	case StepPlaceTile:
		cell := d.randomFootPosition()
		tile_kinds := []string{"floor", "wall", "cover", "platform"}
		position := []float32{float32(cell[0]), float32(cell[1] - 1), float32(cell[2])}
		if d.random.Intn(2) == 0 {
			position[1] = float32(cell[1]) // wall standing on the floor level
		}
		args := writeArgs(revision, gameharness.OpPlaceTile, "", map[string]any{"kind": tile_kinds[d.random.Intn(len(tile_kinds))], "position": position})
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolPlaceTiles, args)}

	case StepBuildPath:
		query, _ := json.Marshal(gameharness.FindPathArgs{
			From: levelsVec(d.config.Anchor), To: pointerVec(d.config.Target), Mode: "build", MaxPlacements: 6,
		})
		plan_result := d.call(gameharness.ToolFindPath, query)
		if plan_result.OK == true {

			plan, _ := plan_result.Data.(gameharness.PathResult)
			if plan.Found == true && len(plan.Placements) != 0 {

				operations := make([]map[string]any, 0, len(plan.Placements))
				for index, placement := range plan.Placements {
					operations = append(operations, map[string]any{
						"id": fmt.Sprintf("build-%d", index), "kind": gameharness.OpPlaceTile,
						"payload": map[string]any{"kind": "floor", "position": placement.Position},
					})
				}
				args, _ := json.Marshal(map[string]any{"expected_revision": revision, "operations": operations})
				return StepReport{Kind: kind, Result: d.call(gameharness.ToolPlaceTiles, args)}

			} else {
				return StepReport{Kind: kind, Result: plan_result}
			}

		} else {
			return StepReport{Kind: kind, Result: plan_result}
		}

	case StepCreateProp:
		position := d.randomFootPosition()
		args := writeArgs(revision, gameharness.OpCreateEntity, "", map[string]any{
			"type": "showcase", "position": position, "kind": "yorp", "state": "idle",
		})
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolCreateEntities, args)}

	case StepSetStyle:
		handles := d.handles()
		if len(handles) != 0 {

			target := handles[d.random.Intn(len(handles))]
			args := writeArgs(revision, gameharness.OpSetStyle, target, map[string]any{"style": "keen1"})
			return StepReport{Kind: kind, Result: d.call(gameharness.ToolSetStyle, args)}

		} else {
			return StepReport{Kind: StepSpawnItem, Result: d.call(gameharness.ToolSpawnItems, writeArgs(revision, gameharness.OpSpawnItem, "", map[string]any{
				"item": "pizza", "position": d.randomFootPosition(),
			}))}
		}

	case StepRemoveOwned:
		owned := d.ownedHandles()
		if len(owned) != 0 {

			target := owned[d.random.Intn(len(owned))]
			args := writeArgs(revision, gameharness.OpRemoveOwned, target, nil)
			return StepReport{Kind: kind, Result: d.call(gameharness.ToolRemoveOwned, args)}

		} else {
			return StepReport{Kind: StepSpawnItem, Result: d.call(gameharness.ToolSpawnItems, writeArgs(revision, gameharness.OpSpawnItem, "", map[string]any{
				"item": "soda", "position": d.randomFootPosition(),
			}))}
		}

	case StepForbidden:
		handles := d.handles()
		target := "base/entity/does_not_exist"
		if len(handles) > 0 {
			target = handles[0]
		}
		args := writeArgs(revision, gameharness.OpRemoveOwned, target, nil)
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolRemoveOwned, args)}

	}
	return StepReport{}

}

func (d *Driver) randomFootPosition() [3]int {

	dx := d.random.Intn(d.config.Radius*2+1) - d.config.Radius
	dz := d.random.Intn(d.config.Radius*2+1) - d.config.Radius
	return [3]int{d.config.Anchor[0] + dx, d.config.Anchor[1], d.config.Anchor[2] + dz}

}

func (d *Driver) call(tool string, args []byte) harness.Result {
	return d.config.Service.Invoke(d.config.Principal, harness.Call{Tool: tool, Args: args})
}

func (d *Driver) handles() []string {

	args, _ := json.Marshal(gameharness.FindEntitiesArgs{Query: "base/", Limit: 20})
	result := d.call(gameharness.ToolFindEntities, args)
	if result.OK == true {

		views, _ := result.Data.([]gameharness.EntityView)
		out := make([]string, 0, len(views))
		for _, view := range views {
			out = append(out, view.Handle)
		}
		return out

	} else {
		return nil
	}

}

func (d *Driver) ownedHandles() []string {

	args, _ := json.Marshal(gameharness.FindEntitiesArgs{Query: "hx_", Limit: 80})
	result := d.call(gameharness.ToolFindEntities, args)
	if result.OK == true {

		views, _ := result.Data.([]gameharness.EntityView)
		out := make([]string, 0, len(views))
		for _, view := range views {
			if view.Owned == true {
				out = append(out, view.Handle)
			}
		}
		return out

	} else {
		return nil
	}

}
