package world

import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import "gokeen/game/components"
import "gokeen/levels"
import "fmt"

// LevelWorld is the built runtime view of a level: ECS entities, physics
// space, stable authored IDs, and the script runtime.
type LevelWorld struct {
	ECS      *ecs.World
	Physics  *physics.World
	Builder  *scene.Builder
	Entities map[string]ecs.EntityID
	Scripts  *script.Engine
	Level    *levels.Level
}

// ApplyPatch applies a precomputed patch at a safe tick boundary. All validation
// has already happened in PlanPatch; unchanged entities retain their runtime
// components and state.
func (w *LevelWorld) ApplyPatch(plan *PatchPlan) (PatchResult, error) {

	var result PatchResult
	if w == nil || plan == nil {
		return result, fmt.Errorf("world.LevelWorld.ApplyPatch: WORLD: nil world or patch plan")
	} else if w.ECS == nil || w.Physics == nil || w.Builder == nil {
		return result, fmt.Errorf("world.LevelWorld.ApplyPatch: WORLD: level world is incomplete")
	} else {

		if plan.StaticChanged == true {

			w.Physics.SetStatic(plan.StaticMesh)
		}

		// Preserve script component state for existing entities while replacing
		// the script engine/module set transactionally.
		type script_state struct {
			state   map[string]any
			enabled bool
		}
		old_scripts := make(map[string]script_state)
		for source_id, entity_id := range w.Entities {

			if component, ok := w.ECS.Get[script.Component](entity_id); ok == true {

				state_copy := make(map[string]any, len(component.State))
				for key, value := range component.State {

					state_copy[key] = value
				}
				old_scripts[source_id] = script_state{state: state_copy, enabled: component.Enabled}

			}
			w.ECS.Remove[script.Component](entity_id)

		}

		for _, source_id := range append(append([]string(nil), plan.Removed...), plan.Updated...) {
			if entity_id, ok := w.Entities[source_id]; ok == true {

				w.destroyEntity(entity_id)
				w.Builder.UnbindID(source_id)
				delete(w.Entities, source_id)

			}
		}

		for _, source_id := range plan.Moved {

			entity_id, ok := w.Entities[source_id]
			placement, has_placement := plan.placements[source_id]
			if ok == false || has_placement == false {

				continue
			}

			if transform, found := w.ECS.Get[components.Transform](entity_id); found == true {

				transform.Reset(placement.Transform)
			}

			if collider, found := w.ECS.Get[components.Collider](entity_id); found == true && collider.Body != 0 {

				w.Physics.SetBodyPosition(collider.Body, placement.Transform.Position)
			}
			result.Moved++

		}

		for _, source_id := range append(append([]string(nil), plan.Added...), plan.Updated...) {

			placement, ok := plan.placements[source_id]
			if ok == false {

				continue
			}

			created, err := w.Builder.Spawn(placement.Prefab, placement)
			if err == nil {
				if len(created) > 0 {

					w.Entities[source_id] = created[0]
				}
			} else {
				return result, fmt.Errorf("world.LevelWorld.ApplyPatch: WORLD: spawn patch entity %q: %w", source_id, err)
			}

		}

		// Reattach script components with preserved local state for unchanged
		// entities and fresh bindings for new/changed ones.
		for source_id, entity_id := range w.Entities {

			module := plan.entityScripts[source_id]
			if module == "" {

				continue
			}

			component := script.Component{Module: module, Enabled: true}
			if previous, ok := old_scripts[source_id]; ok == true {

				component.State = previous.state
				component.Enabled = previous.enabled

			}
			_ = w.ECS.Set(entity_id, component)

		}

		w.Scripts = plan.Scripts
		w.Level = plan.Next
		result.Added = len(plan.Added)
		result.Updated = len(plan.Updated)
		result.Removed = len(plan.Removed)
		return result, nil

	}

}

// destroyEntity removes an entity's physics body before destroying it.
func (w *LevelWorld) destroyEntity(entity_id ecs.EntityID) {

	if collider, ok := w.ECS.Get[components.Collider](entity_id); ok == true && collider.Body != 0 {

		w.Physics.RemoveBody(collider.Body)
	}

	w.ECS.Destroy(entity_id)

}
