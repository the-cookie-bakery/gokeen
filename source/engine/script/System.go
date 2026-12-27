package script

import "gokeen/engine/ecs"

// System runs enabled script components every fixed tick. Scripts operate
// through a Context and deferred CommandQueue so world iteration stays safe.
type System struct {
	Engine     *Engine
	Queue      *ecs.CommandQueue
	NewContext func(world *ecs.World) Context
	Priority   int
	OnEmit     func(Emitted)
	time       float32
}

// Name identifies the script system.
func (s *System) Name() string {
	return "script"
}

// Order returns the fixed-step ordering priority.
func (s *System) Order() int {
	return s.Priority
}

// Step executes the tick event for every enabled script component.
func (s *System) Step(world *ecs.World, dt float32) error {

	if (s == nil || s.Engine == nil || world == nil) == false {

		s.time += dt
		if err := s.stepTimers(world, dt); err == nil {
			return s.runEvent(world, "tick", nil)
		} else {
			return err
		}

	} else {
		return nil
	}

}

// stepTimers decrements scheduled events and dispatches due events.
func (s *System) stepTimers(world *ecs.World, dt float32) error {

	type due_event struct {
		entity ecs.EntityID
		timer  Timer
	}
	var due []due_event
	world.Store[Timers]().Each(func(entity_id ecs.EntityID, timers *Timers) {

		kept := timers.Items[:0]
		for _, timer := range timers.Items {

			timer.Remaining -= dt
			if timer.Remaining <= 0 {

				due = append(due, due_event{entity: entity_id, timer: timer})
				if timer.Repeat > 0 {

					timer.Remaining += timer.Repeat
					kept = append(kept, timer)

				}
				continue

			}
			kept = append(kept, timer)

		}
		timers.Items = kept

	})
	for _, item := range due {

		args := cloneArgs(item.timer.Args)
		if args == nil {
			args = Args{}
		}
		args["entity"] = item.entity
		if err := s.runEvent(world, item.timer.Event, args); err != nil {

			return err
		}

	}
	return nil

}

// Dispatch runs one named event on every enabled script component.
func (s *System) Dispatch(world *ecs.World, event string, event_args Args) error {

	if (s == nil || s.Engine == nil || world == nil) == false {
		return s.runEvent(world, event, event_args)
	} else {
		return nil
	}

}

// runEvent executes one event across script components and applies queued
// mutations after all scripts have run.
func (s *System) runEvent(world *ecs.World, event string, event_args Args) error {

	queue := s.Queue
	if queue == nil {

		queue = ecs.NewCommandQueue()
	}

	entities := world.Store[Component]().IDs()
	for _, entity_id := range entities {

		component, ok := world.Get[Component](entity_id)
		if ok == false || component.Enabled == false || component.Module == "" {

			continue
		}

		var ctx Context
		if s.NewContext != nil {

			ctx = s.NewContext(world)
		}

		if ctx == nil {

			ctx = NewExecution(world, queue, nil, nil, s.time)
		} else if execution, is_execution := ctx.(*Execution); is_execution == true {

			execution.time = s.time
			if execution.queue == nil {

				execution.queue = queue
			}

		}

		args := Args{
			"entity": entity_id,
			"time":   s.time,
		}
		for key, value := range event_args {

			if key != "entity" {

				args[key] = value
			}
		}

		if err := s.Engine.Run(ctx, component.Module, event, args); err == nil {
			if execution, ok := ctx.(*Execution); ok == true && s.OnEmit != nil {

				for _, emitted := range execution.TakeEmitted() {

					s.OnEmit(emitted)
				}
			}
		} else {
			return err
		}

	}

	queue.Apply(world)
	return nil

}
