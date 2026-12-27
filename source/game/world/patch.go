package world

import "encoding/json"
import "fmt"
import "sort"
import "strings"

import "gokeen/assets"
import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import "gokeen/game/components"
import "gokeen/game/scripting"
import "gokeen/levels"

// PatchPlan is a validated, immutable description of the changes needed to
// update a LevelWorld from one level snapshot to another.
type PatchPlan struct {
	Current       *levels.Level
	Next          *levels.Level
	StaticChanged bool
	StaticMesh    *physics.Mesh
	Scripts       *script.Engine
	Added         []string
	Moved         []string
	Updated       []string
	Removed       []string
	placements    map[string]scene.Placement
	entityScripts map[string]string
}

// PatchResult counts entities changed by ApplyPatch.
type PatchResult struct {
	Added   int
	Moved   int
	Updated int
	Removed int
}

type placementRecord struct {
	placement scene.Placement
	canonical string
	propsJSON string
	static    bool
}

// BuildScriptEngine compiles and validates all embedded script modules for a
// level.
func BuildScriptEngine(level *levels.Level) (*script.Engine, error) {
	engine := script.NewEngine()
	if err := scripting.NewBuiltins().Register(engine); err != nil {

		return nil, err
	}

	if level == nil {

		return engine, nil
	}

	for _, spec := range level.Scripts {
		module, err := script.ParseModule(spec.Module)
		if err != nil {

			return nil, fmt.Errorf("WORLD: script %q: %w", spec.ID, err)
		}

		if spec.ID != "" && module.ID != spec.ID {

			return nil, fmt.Errorf("WORLD: script %q module id is %q", spec.ID, module.ID)
		}

		diagnostics := engine.Validate(module)
		if len(diagnostics) > 0 {
			messages := make([]string, 0, len(diagnostics))
			for _, diagnostic := range diagnostics {

				messages = append(messages, diagnostic.String())
			}
			return nil, fmt.Errorf("WORLD: script %q invalid: %s", spec.ID, strings.Join(messages, "; "))
		}

		if err := engine.RegisterModule(module); err != nil {

			return nil, err
		}
	}
	return engine, nil
}

// PlanPatch validates next and diffs it against current by authored object ID.
// No world state is mutated; invalid patches fail before ApplyPatch is called.
func PlanPatch(store *assets.Store, current *levels.Level, next *levels.Level, resolver levels.AssetResolver, registry *levels.Registry) (*PatchPlan, error) {
	if current == nil || next == nil {

		return nil, fmt.Errorf("WORLD: nil level in patch")
	}

	if registry == nil {

		registry = levels.BuiltinRegistry()
	}

	copy_level := *next
	if err := copy_level.Validate(resolver, registry); err != nil {

		return nil, fmt.Errorf("WORLD: validate patch level: %w", err)
	}

	scripts_engine, err := BuildScriptEngine(next)
	if err != nil {

		return nil, err
	}

	current_records, _, err := placementRecords(current)
	if err != nil {

		return nil, err
	}

	next_records, next_placements, err := placementRecords(next)
	if err != nil {

		return nil, err
	}

	plan := &PatchPlan{
		Current: current, Next: next, Scripts: scripts_engine,
		placements: next_placements, entityScripts: make(map[string]string),
	}
	for _, entity := range next.Entities {
		if entity.Script != "" {

			plan.entityScripts[entity.ID] = entity.Script
		}
	}

	for id, record := range next_records {
		previous, exists := current_records[id]
		if exists == false {

			plan.Added = append(plan.Added, id)
			if record.static == true {

				plan.StaticChanged = true
			}
			continue
		}

		if record.canonical == previous.canonical {

			continue
		}

		if record.static == true || previous.static == true {

			plan.StaticChanged = true
			plan.Updated = append(plan.Updated, id)
			continue
		}

		if record.placement.Prefab == previous.placement.Prefab && record.propsJSON == previous.propsJSON {

			plan.Moved = append(plan.Moved, id)
			continue
		}

		plan.Updated = append(plan.Updated, id)
	}

	for id, previous := range current_records {
		if _, exists := next_records[id]; exists == false {

			plan.Removed = append(plan.Removed, id)
			if previous.static == true {

				plan.StaticChanged = true
			}
		}
	}

	sort.Strings(plan.Added)
	sort.Strings(plan.Moved)
	sort.Strings(plan.Updated)
	sort.Strings(plan.Removed)

	if plan.StaticChanged == true {
		if store == nil {

			return nil, fmt.Errorf("WORLD: static geometry changed without an asset store")
		}

		static_mesh, err := BuildStaticMesh(store, next)
		if err != nil {

			return nil, err
		}

		plan.StaticMesh = static_mesh
	}

	return plan, nil
}

// placementRecords maps authored object IDs to their generic placements and
// canonical comparison keys.
func placementRecords(level *levels.Level) (map[string]placementRecord, map[string]scene.Placement, error) {
	definition, err := levelDefinition(level)
	if err != nil {

		return nil, nil, err
	}

	records := make(map[string]placementRecord, len(definition.Placements))
	placements := make(map[string]scene.Placement, len(definition.Placements))
	for _, placement := range definition.Placements {
		props_json, err := json.Marshal(placement.Properties)
		if err != nil {

			return nil, nil, fmt.Errorf("WORLD: marshal placement %q properties: %w", placement.ID, err)
		}

		canonical_data, err := json.Marshal(struct {
			Prefab     string
			Transform  any
			Properties json.RawMessage
		}{
			Prefab: placement.Prefab, Transform: placement.Transform, Properties: props_json,
		})
		if err != nil {

			return nil, nil, err
		}

		records[placement.ID] = placementRecord{
			placement: placement,
			canonical: string(canonical_data),
			propsJSON: string(props_json),
			static:    placement.Prefab == "geometry" || placement.Prefab == "tile",
		}
		placements[placement.ID] = placement
	}
	return records, placements, nil
}

// ApplyPatch applies a precomputed patch at a safe tick boundary. All validation
// has already happened in PlanPatch; unchanged entities retain their runtime
// components and state.
func (w *LevelWorld) ApplyPatch(plan *PatchPlan) (PatchResult, error) {
	var result PatchResult
	if w == nil || plan == nil {

		return result, fmt.Errorf("WORLD: nil world or patch plan")
	}

	if w.ECS == nil || w.Physics == nil || w.Builder == nil {

		return result, fmt.Errorf("WORLD: level world is incomplete")
	}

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
		if err != nil {

			return result, fmt.Errorf("WORLD: spawn patch entity %q: %w", source_id, err)
		}

		if len(created) > 0 {

			w.Entities[source_id] = created[0]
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

// destroyEntity removes an entity's physics body before destroying it.
func (w *LevelWorld) destroyEntity(entity_id ecs.EntityID) {
	if collider, ok := w.ECS.Get[components.Collider](entity_id); ok == true && collider.Body != 0 {

		w.Physics.RemoveBody(collider.Body)
	}

	w.ECS.Destroy(entity_id)
}
