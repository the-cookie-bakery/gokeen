// Package testdriver contains a seeded, public-API-only tool caller used to
// exercise the world harness without an LLM. It never receives backend,
// session, overlay, or ECS references.
package testdriver

import (
	"encoding/json"
	"fmt"
	"math/rand"

	gameharness "gokeen/game/harness"
	"gokeen/harness"
	"gokeen/levels"
)

// StepKind identifies the intent selected by one driver step.
type StepKind string

const (
	StepSpawnItem   StepKind = "spawn_item"
	StepPlaceTile   StepKind = "place_tile"
	StepBuildPath   StepKind = "build_path"
	StepCreateProp  StepKind = "create_entity"
	StepSetStyle    StepKind = "set_style"
	StepRemoveOwned StepKind = "remove_owned"
	StepForbidden   StepKind = "forbidden_remove"
)

// Config configures a deterministic caller. Anchor is a walkable feet position
// used as the centre for random attempts. Radius is the horizontal cell range.
type Config struct {
	Service   *harness.Service
	Principal harness.Principal
	Seed      int64
	Stress    bool
	Anchor    [3]int
	Radius    int
	Target    [3]int
}

// Driver is not safe for concurrent use.
type Driver struct {
	config Config
	random *rand.Rand
}

// StepReport pairs the chosen intent with the unchanged harness result.
type StepReport struct {
	Kind   StepKind
	Result harness.Result
}

// New constructs a deterministic driver.
func New(config Config) (*Driver, error) {
	if config.Service == nil {
		return nil, fmt.Errorf("testdriver.New: nil service")
	}
	if config.Radius <= 0 {
		config.Radius = 2
	}
	return &Driver{config: config, random: rand.New(rand.NewSource(config.Seed))}, nil
}

// Step performs exactly one tool invocation using the current revision.
func (d *Driver) Step() StepReport {
	revision := d.config.Service.Revision()
	kind := StepSpawnItem
	if d.config.Stress {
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
		tileKinds := []string{"floor", "wall", "cover", "platform"}
		position := []float32{float32(cell[0]), float32(cell[1] - 1), float32(cell[2])}
		if d.random.Intn(2) == 0 {
			position[1] = float32(cell[1]) // wall standing on the floor level
		}
		args := writeArgs(revision, gameharness.OpPlaceTile, "", map[string]any{"kind": tileKinds[d.random.Intn(len(tileKinds))], "position": position})
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolPlaceTiles, args)}
	case StepBuildPath:
		query, _ := json.Marshal(gameharness.FindPathArgs{
			From: levelsVec(d.config.Anchor), To: pointerVec(d.config.Target), Mode: "build", MaxPlacements: 6,
		})
		planResult := d.call(gameharness.ToolFindPath, query)
		if planResult.OK == false {
			return StepReport{Kind: kind, Result: planResult}
		}
		plan, _ := planResult.Data.(gameharness.PathResult)
		if plan.Found == false || len(plan.Placements) == 0 {
			return StepReport{Kind: kind, Result: planResult}
		}
		operations := make([]map[string]any, 0, len(plan.Placements))
		for index, placement := range plan.Placements {
			operations = append(operations, map[string]any{
				"id": fmt.Sprintf("build-%d", index), "kind": gameharness.OpPlaceTile,
				"payload": map[string]any{"kind": "floor", "position": placement.Position},
			})
		}
		args, _ := json.Marshal(map[string]any{"expected_revision": revision, "operations": operations})
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolPlaceTiles, args)}
	case StepCreateProp:
		position := d.randomFootPosition()
		args := writeArgs(revision, gameharness.OpCreateEntity, "", map[string]any{
			"type": "showcase", "position": position, "kind": "yorp", "state": "idle",
		})
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolCreateEntities, args)}
	case StepSetStyle:
		handles := d.handles()
		if len(handles) == 0 {
			return StepReport{Kind: StepSpawnItem, Result: d.call(gameharness.ToolSpawnItems, writeArgs(revision, gameharness.OpSpawnItem, "", map[string]any{
				"item": "pizza", "position": d.randomFootPosition(),
			}))}
		}
		target := handles[d.random.Intn(len(handles))]
		args := writeArgs(revision, gameharness.OpSetStyle, target, map[string]any{"style": "keen1"})
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolSetStyle, args)}
	case StepRemoveOwned:
		owned := d.ownedHandles()
		if len(owned) == 0 {
			return StepReport{Kind: StepSpawnItem, Result: d.call(gameharness.ToolSpawnItems, writeArgs(revision, gameharness.OpSpawnItem, "", map[string]any{
				"item": "soda", "position": d.randomFootPosition(),
			}))}
		}
		target := owned[d.random.Intn(len(owned))]
		args := writeArgs(revision, gameharness.OpRemoveOwned, target, nil)
		return StepReport{Kind: kind, Result: d.call(gameharness.ToolRemoveOwned, args)}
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

func writeArgs(revision harness.Revision, kind, target string, payload map[string]any) []byte {
	operation := map[string]any{"id": fmt.Sprintf("op-%d-%s", revision, kind), "kind": kind}
	if target != "" {
		operation["target"] = target
	}
	if payload != nil {
		operation["payload"] = payload
	}
	args, _ := json.Marshal(map[string]any{"expected_revision": revision, "operations": []map[string]any{operation}})
	return args
}

func (d *Driver) handles() []string {
	args, _ := json.Marshal(gameharness.FindEntitiesArgs{Query: "base/", Limit: 20})
	result := d.call(gameharness.ToolFindEntities, args)
	if result.OK == false {
		return nil
	}
	views, _ := result.Data.([]gameharness.EntityView)
	out := make([]string, 0, len(views))
	for _, view := range views {
		out = append(out, view.Handle)
	}
	return out
}

func (d *Driver) ownedHandles() []string {
	args, _ := json.Marshal(gameharness.FindEntitiesArgs{Query: "hx_", Limit: 80})
	result := d.call(gameharness.ToolFindEntities, args)
	if result.OK == false {
		return nil
	}
	views, _ := result.Data.([]gameharness.EntityView)
	out := make([]string, 0, len(views))
	for _, view := range views {
		if view.Owned {
			out = append(out, view.Handle)
		}
	}
	return out
}

func levelsVec(value [3]int) levels.Vec3 {
	return levels.Vec3{float32(value[0]), float32(value[1]), float32(value[2])}
}

func pointerVec(value [3]int) *levels.Vec3 {
	converted := levelsVec(value)
	return &converted
}
