package scripting

import "encoding/json"
import "fmt"
import enginecamera "gokeen/engine/camera"
import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/script"
import "gokeen/game/components"
import "gokeen/levels"

// Builtins registers the standard entity, event, objective, and camera script
// actions and conditions on an engine script runtime.
type Builtins struct {
}

// NewBuiltins creates the builtin action registrar.
func NewBuiltins() *Builtins {
	return &Builtins{}
}

// Register installs all builtin actions and conditions.
func (b *Builtins) Register(engine *script.Engine) error {
	if engine == nil {

		return nil
	}

	actions := []script.Action{
		&Action{
			ActionName: "emit_event",
			Handler: func(ctx script.Context, args script.Args) error {
				event := args.String("event", "")
				ctx.Emit(event, args)
				return nil
			},
		},
		&Action{
			ActionName: "objective_complete",
			Handler: func(ctx script.Context, args script.Args) error {
				ctx.Emit("objective_complete", args)
				return nil
			},
		},
		&Action{
			ActionName: "variable_set",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				name := args.String("name", "")
				value := args.Float("value", 0)
				if ok == false || name == "" {

					return nil
				}

				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if variables, found := world.Get[components.Variables](entity_id); found == true {

						variables.Set(name, value)
					} else {

						variables := components.Variables{}
						variables.Set(name, value)
						_ = world.Set(entity_id, variables)
					}
				}))
				return nil
			},
		},
		&Action{
			ActionName: "variable_add",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				name := args.String("name", "")
				amount := args.Float("amount", 1)
				if ok == false || name == "" {

					return nil
				}

				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if variables, found := world.Get[components.Variables](entity_id); found == true {

						variables.Add(name, amount)
					} else {

						variables := components.Variables{}
						variables.Add(name, amount)
						_ = world.Set(entity_id, variables)
					}
				}))
				return nil
			},
		},
		&Action{
			ActionName: "schedule_event",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := args.Entity("entity")
				event_name := args.String("event", "")
				if ok == false || event_name == "" {

					return nil
				}

				timer := script.Timer{
					ID:        args.String("timer_id", args.String("id", "")),
					Event:     event_name,
					Remaining: args.Float("delay", 0),
					Repeat:    args.Float("repeat", 0),
				}
				if nested, found := args.LookupPath("args"); found == true {
					if nested_map, is_map := nested.(map[string]any); is_map == true {

						timer.Args = script.Args(nested_map)
					}
				}
				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if timers, found := world.Get[script.Timers](entity_id); found == true {

						timers.Add(timer)
					} else {

						timers := script.Timers{}
						timers.Add(timer)
						_ = world.Set(entity_id, timers)
					}
				}))
				return nil
			},
		},
		&Action{
			ActionName: "cancel_timer",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := args.Entity("entity")
				timer_id := args.String("timer_id", args.String("id", ""))
				if ok == false || timer_id == "" {

					return nil
				}

				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if timers, found := world.Get[script.Timers](entity_id); found == true {

						timers.Cancel(timer_id)
					}
				}))
				return nil
			},
		},
		&Action{
			ActionName: "entity_set_parent",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}
				parent_source := args.String("parent", "")
				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if parent_source == "" {

						world.Remove[components.Parent](entity_id)
						return
					}
					parent_id, found := ctx.Resolve(parent_source)
					if found == false || parent_id == entity_id {

						return
					}
					_ = world.Set(entity_id, components.Parent{Entity: parent_id})
				}))
				return nil
			},
		},
		&Action{
			ActionName: "entity_set_owner",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}
				owner := args.Int("owner", 0)
				team := args.String("team", "")
				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					value := components.Ownership{Owner: owner, Team: team}
					if existing, found := world.Get[components.Ownership](entity_id); found == true {
						if args["owner"] == nil {
							value.Owner = existing.Owner
						}
						if team == "" {
							value.Team = existing.Team
						}
					}
					_ = world.Set(entity_id, value)
				}))
				return nil
			},
		},
		&Action{
			ActionName: "checkpoint_save",
			Handler: func(ctx script.Context, args script.Args) error {
				ctx.Emit("checkpoint_save", args)
				return nil
			},
		},
		&Action{
			ActionName: "level_transition",
			Handler: func(ctx script.Context, args script.Args) error {
				ctx.Emit("level_transition", args)
				return nil
			},
		},
		&Action{
			ActionName: "camera_follow",
			Handler: func(ctx script.Context, args script.Args) error {
				target_id := args.String("target", "")
				offset := maths.V3(args.Float("offset_x", 0), args.Float("offset_y", 3), args.Float("offset_z", 6))
				look := maths.V3(args.Float("look_x", 0), args.Float("look_y", 0), args.Float("look_z", 0))
				request := enginecamera.Request{
					Kind: enginecamera.RequestCut, Mode: enginecamera.ModeScripted,
					FollowTarget: target_id, FollowOffset: offset, FollowLook: look,
					FieldOfView: args.Float("fov", 0), Easing: args.String("easing", "smoothstep"),
				}
				if args.Float("duration", 0) > 0 {

					request.Kind = enginecamera.RequestBlend
					request.Duration = args.Float("duration", 0)
				}
				ctx.RequestCamera(request)
				return nil
			},
		},
		&Action{
			ActionName: "entity_spawn",
			Handler: func(ctx script.Context, args script.Args) error {
				prefab := args.String("prefab", "")
				if prefab == "" {

					return fmt.Errorf("SCRIPT: entity_spawn requires prefab")
				}

				var properties any
				var raw_properties []byte
				if raw := args.String("properties", ""); raw != "" {
					raw_properties = []byte(raw)
					registry := levels.BuiltinRegistry()
					if registry.Has(prefab) == true {
						decoded, err := registry.Decode(prefab, json.RawMessage(raw))
						if err != nil {

							return err
						}
						properties = decoded
					}
				}

				transform := maths.Transform{
					Position: maths.V3(args.Float("x", 0), args.Float("y", 0), args.Float("z", 0)),
					Rotation: maths.QFromEulerDegrees(args.Float("pitch", 0), args.Float("yaw", 0), args.Float("roll", 0)),
					Scale:    maths.V3(1, 1, 1),
				}
				_, err := ctx.Spawn(script.SpawnRequest{
					ID: args.String("id", ""), Prefab: prefab, Transform: transform,
					Properties: properties, RawProperties: raw_properties,
				})
				return err
			},
		},
		&Action{
			ActionName: "entity_destroy",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}

				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					world.Destroy(entity_id)
				}))
				return nil
			},
		},
		&Action{
			ActionName: "entity_set_position",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}

				world := ctx.World()
				if transform, found := world.Get[components.Transform](entity_id); found == true {
					value := transform.Value
					value.Position = maths.V3(args.Float("x", value.Position.X), args.Float("y", value.Position.Y), args.Float("z", value.Position.Z))
					transform.Reset(value)
				}

				return nil
			},
		},
		&Action{
			ActionName: "entity_set_rotation",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}

				world := ctx.World()
				if transform, found := world.Get[components.Transform](entity_id); found == true {
					value := transform.Value
					value.Rotation = maths.QFromEulerDegrees(args.Float("pitch", 0), args.Float("yaw", 0), args.Float("roll", 0))
					transform.Reset(value)
				}

				return nil
			},
		},
		&Action{
			ActionName: "entity_set_scale",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}

				world := ctx.World()
				if transform, found := world.Get[components.Transform](entity_id); found == true {
					value := transform.Value
					scale := value.Scale
					if scale.X == 0 && scale.Y == 0 && scale.Z == 0 {

						scale = maths.V3(1, 1, 1)
					}

					value.Scale = maths.V3(args.Float("x", scale.X), args.Float("y", scale.Y), args.Float("z", scale.Z))
					transform.Reset(value)
				}

				return nil
			},
		},
		&Action{
			ActionName: "entity_set_velocity",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}

				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					_ = world.Set(entity_id, components.Velocity{
						Linear: maths.V3(args.Float("x", 0), args.Float("y", 0), args.Float("z", 0)),
					})
				}))
				return nil
			},
		},
		&Action{
			ActionName: "entity_set_health",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}

				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if health, found := world.Get[components.Health](entity_id); found == true {
						current := args.Int("current", health.Current)
						max_health := args.Int("max", health.Max)
						health.Current = current
						health.Max = max_health
					} else {

						_ = world.Set(entity_id, components.Health{
							Current: args.Int("current", 0), Max: args.Int("max", args.Int("current", 0)),
						})
					}
				}))
				return nil
			},
		},
		&Action{
			ActionName: "entity_apply_damage",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return nil
				}

				amount := args.Int("amount", 0)
				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if health, found := world.Get[components.Health](entity_id); found == true {

						health.Damage(amount)
					}
				}))
				return nil
			},
		},
		&Action{
			ActionName: "entity_add_tag",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				tag := args.String("tag", "")
				if ok == false || tag == "" {

					return nil
				}

				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if tags, found := world.Get[components.Tags](entity_id); found == true {

						tags.Add(tag)
					} else {

						tags := components.Tags{}
						tags.Add(tag)
						_ = world.Set(entity_id, tags)
					}
				}))
				return nil
			},
		},
		&Action{
			ActionName: "entity_remove_tag",
			Handler: func(ctx script.Context, args script.Args) error {
				entity_id, ok := resolveTarget(ctx, args)
				tag := args.String("tag", "")
				if ok == false || tag == "" {

					return nil
				}

				ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
					if tags, found := world.Get[components.Tags](entity_id); found == true {

						tags.Remove(tag)
					}
				}))
				return nil
			},
		},
		&Action{
			ActionName: "camera_set_mode",
			Handler: func(ctx script.Context, args script.Args) error {
				mode := parseCameraMode(args.String("mode", "first_person"))
				request := enginecamera.Request{
					Kind:        enginecamera.RequestCut,
					Mode:        mode,
					FieldOfView: args.Float("fov", 0),
					Easing:      args.String("easing", "smoothstep"),
				}
				if args.Float("duration", 0) > 0 {

					request.Kind = enginecamera.RequestBlend
					request.Duration = args.Float("duration", 0)
				}

				ctx.RequestCamera(request)
				return nil
			},
		},
		&Action{
			ActionName: "camera_project",
			Handler: func(ctx script.Context, args script.Args) error {
				projection := enginecamera.ProjectionPerspective
				if args.String("projection", "perspective") == "orthographic" {

					projection = enginecamera.ProjectionOrthographic
				}

				ctx.RequestCamera(enginecamera.Request{
					Kind:        enginecamera.RequestCut,
					Projection:  projection,
					FieldOfView: args.Float("fov", 0),
					OrthoHeight: args.Float("ortho_height", 0),
				})
				return nil
			},
		},
		&Action{
			ActionName: "camera_shake",
			Handler: func(ctx script.Context, args script.Args) error {
				ctx.RequestCamera(enginecamera.Request{
					Kind:  enginecamera.RequestCut,
					Shake: args.Float("amplitude", 0.25),
				})
				return nil
			},
		},
		&Action{
			ActionName: "camera_cut",
			Handler: func(ctx script.Context, args script.Args) error {
				ctx.RequestCamera(cameraPoseRequest(args, enginecamera.RequestCut))
				return nil
			},
		},
		&Action{
			ActionName: "camera_blend",
			Handler: func(ctx script.Context, args script.Args) error {
				ctx.RequestCamera(cameraPoseRequest(args, enginecamera.RequestBlend))
				return nil
			},
		},
	}
	for _, action := range actions {
		if err := engine.RegisterAction(action); err != nil {

			return err
		}
	}

	conditions := []script.Condition{
		&Condition{
			ConditionName: "entity_alive",
			Predicate: func(ctx script.Context, args script.Args) bool {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return false
				}

				return ctx.World().Alive(entity_id)
			},
		},
		&Condition{
			ConditionName: "time_after",
			Predicate: func(ctx script.Context, args script.Args) bool {
				return ctx.Time() >= args.Float("seconds", 0)
			},
		},
		&Condition{
			ConditionName: "entity_has_tag",
			Predicate: func(ctx script.Context, args script.Args) bool {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return false
				}

				tags, found := ctx.World().Get[components.Tags](entity_id)
				if found == false {

					return false
				}

				return tags.Has(args.String("tag", ""))
			},
		},
		&Condition{
			ConditionName: "health_below",
			Predicate: func(ctx script.Context, args script.Args) bool {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return false
				}

				health, found := ctx.World().Get[components.Health](entity_id)
				if found == false {

					return false
				}

				return float32(health.Current) < args.Float("value", 0)
			},
		},
		&Condition{
			ConditionName: "variable_at_least",
			Predicate: func(ctx script.Context, args script.Args) bool {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return false
				}

				variables, found := ctx.World().Get[components.Variables](entity_id)
				if found == false {

					return false
				}

				return variables.Get(args.String("name", "")) >= args.Float("value", 0)
			},
		},
		&Condition{
			ConditionName: "variable_equals",
			Predicate: func(ctx script.Context, args script.Args) bool {
				entity_id, ok := resolveTarget(ctx, args)
				if ok == false {

					return false
				}

				variables, found := ctx.World().Get[components.Variables](entity_id)
				if found == false {

					return false
				}

				return variables.Get(args.String("name", "")) == args.Float("value", 0)
			},
		},
		&Condition{
			ConditionName: "arg_at_least",
			Predicate: func(ctx script.Context, args script.Args) bool {
				_ = ctx
				key := args.String("key", "")
				if key == "" {

					return false
				}

				return args.Float(key, 0) >= args.Float("value", 0)
			},
		},
		&Condition{
			ConditionName: "arg_equals",
			Predicate: func(ctx script.Context, args script.Args) bool {
				_ = ctx
				key := args.String("key", "")
				if key == "" {

					return false
				}

				if _, is_bool := args["value"].(bool); is_bool == true {

					return args.Bool(key, false) == args.Bool("value", false)
				}

				if text, is_string := args["value"].(string); is_string == true {

					return args.String(key, "") == text
				}

				return args.Float(key, 0) == args.Float("value", 0)
			},
		},
		&Condition{
			ConditionName: "distance_below",
			Predicate: func(ctx script.Context, args script.Args) bool {
				first_id, first_ok := resolveTarget(ctx, args)
				second_source := args.String("target", "")
				if first_ok == false || second_source == "" {

					return false
				}

				second_id, second_ok := ctx.Resolve(second_source)
				if second_ok == false {

					return false
				}

				first, has_first := ctx.World().Get[components.Transform](first_id)
				second, has_second := ctx.World().Get[components.Transform](second_id)
				if has_first == false || has_second == false {

					return false
				}

				return first.Value.Position.Distance(second.Value.Position) <= args.Float("distance", 0)
			},
		},
	}
	for _, condition := range conditions {
		if err := engine.RegisterCondition(condition); err != nil {

			return err
		}
	}

	return nil
}

// cameraPoseRequest builds an explicit eye/target camera request.
func cameraPoseRequest(args script.Args, kind enginecamera.RequestKind) enginecamera.Request {
	eye := maths.V3(args.Float("eye_x", 0), args.Float("eye_y", 0), args.Float("eye_z", 0))
	target := maths.V3(args.Float("target_x", 0), args.Float("target_y", 0), args.Float("target_z", 0))
	if _, has_target := args["target_x"]; has_target == false {
		if _, has_target_y := args["target_y"]; has_target_y == false {
			if _, has_target_z := args["target_z"]; has_target_z == false {

				target = eye.Add(maths.V3(0, 0, -1))
			}
		}
	}

	projection := enginecamera.ProjectionPerspective
	if args.String("projection", "perspective") == "orthographic" {

		projection = enginecamera.ProjectionOrthographic
	}

	request := enginecamera.Request{
		Kind: kind,
		State: enginecamera.State{
			Eye:    eye,
			Target: target,
			Up:     maths.V3(0, 1, 0),
			Projection: enginecamera.Projection{
				Kind:        projection,
				FieldOfView: args.Float("fov", 75*maths.DegToRad),
				Near:        args.Float("near", 0.05),
				Far:         args.Float("far", 250),
				OrthoHeight: args.Float("ortho_height", 2),
			},
		},
		Duration: args.Float("duration", 0),
		Easing:   args.String("easing", "smoothstep"),
		Shake:    args.Float("shake", 0),
	}
	if kind == enginecamera.RequestBlend && request.Duration <= 0 {

		request.Duration = 0.5
	}

	return request
}

// resolveTarget resolves an entity handle from args["entity"] or args["id"].
func resolveTarget(ctx script.Context, args script.Args) (ecs.EntityID, bool) {
	source_id := args.String("id", "")
	if source_id != "" && ctx != nil {

		return ctx.Resolve(source_id)
	}

	if entity_id, ok := args.Entity("entity"); ok == true {

		return entity_id, true
	}

	return 0, false
}

// parseCameraMode converts a script string into a camera mode.
func parseCameraMode(value string) enginecamera.Mode {
	switch value {
	case "third_person":
		return enginecamera.ModeThirdPerson
	case "scripted":
		return enginecamera.ModeScripted
	default:
		return enginecamera.ModeFirstPerson
	}
}
