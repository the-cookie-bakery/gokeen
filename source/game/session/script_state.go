package session

import "encoding/json"
import "sort"
import "gokeen/engine/ecs"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import "gokeen/game/components"
import maths "gokeen/engine/mathematics"
import "gokeen/levels"

// snapshotScriptState captures entity variables and tags keyed by stable source
// IDs so snapshots do not depend on runtime ECS slot numbering.
func (s *Session) snapshotScriptState() ([]ScriptVariableView, []ScriptTagView) {
	if s == nil || s.ecs == nil {

		return nil, nil
	}

	var variables []ScriptVariableView
	s.ecs.Store[components.Variables]().Each(func(entity_id ecs.EntityID, value *components.Variables) {
		source_id := s.sourceIDForEntity(entity_id)
		if source_id == "" {

			return
		}

		names := make([]string, 0, len(value.Values))
		for name := range value.Values {

			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {

			variables = append(variables, ScriptVariableView{
				Entity: source_id, Name: name, Value: value.Values[name],
			})
		}
	})
	sort.Slice(variables, func(i, j int) bool {
		if variables[i].Entity != variables[j].Entity {

			return variables[i].Entity < variables[j].Entity
		}
		return variables[i].Name < variables[j].Name
	})

	var tags []ScriptTagView
	s.ecs.Store[components.Tags]().Each(func(entity_id ecs.EntityID, value *components.Tags) {
		source_id := s.sourceIDForEntity(entity_id)
		if source_id == "" {

			return
		}

		for _, tag := range value.Values {

			tags = append(tags, ScriptTagView{Entity: source_id, Tag: tag})
		}
	})
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].Entity != tags[j].Entity {

			return tags[i].Entity < tags[j].Entity
		}
		return tags[i].Tag < tags[j].Tag
	})
	return variables, tags
}

// sourceIDForEntity returns the authored source ID for an entity.
func (s *Session) sourceIDForEntity(entity_id ecs.EntityID) string {
	if s.levelWorld != nil && s.levelWorld.Builder != nil {
		for source_id, mapped := range s.levelWorld.Entities {
			if mapped == entity_id {

				return source_id
			}
		}
	}
	if identity, ok := s.ecs.Get[components.Identity](entity_id); ok == true {

		return identity.SourceID
	}
	return ""
}

// ApplyScriptState replaces replicated script objectives, variables, and tags
// in the session ECS world.
func (s *Session) ApplyScriptState(snap Snapshot) {
	if s == nil {

		return
	}
	if s.ecs == nil {

		s.ecs = ecs.NewWorld()
	}
	s.objectives = make(map[string]bool, len(snap.Objectives))
	s.objectiveOrder = append([]string(nil), snap.Objectives...)
	for _, id := range snap.Objectives {

		s.objectives[id] = true
		entity_id := s.DefineObjective(id, "", true)
		if entity_id != 0 {
			if objective, ok := s.ecs.Get[components.Objective](entity_id); ok == true {
				objective.Completed = true
			}
		}
	}
	for _, variable := range snap.Variables {
		entity_id := s.entityForSource(variable.Entity)
		if variables, ok := s.ecs.Get[components.Variables](entity_id); ok == true {

			variables.Set(variable.Name, variable.Value)
		} else {

			variables := components.Variables{}
			variables.Set(variable.Name, variable.Value)
			_ = s.ecs.Set(entity_id, variables)
		}
	}
	// Clear existing tag components before applying the replicated tag set.
	s.ecs.Store[components.Tags]().Each(func(entity_id ecs.EntityID, value *components.Tags) {
		value.Values = nil
	})
	for _, tag := range snap.Tags {
		entity_id := s.entityForSource(tag.Entity)
		if tags, ok := s.ecs.Get[components.Tags](entity_id); ok == true {

			tags.Add(tag.Tag)
		} else {

			tags := components.Tags{}
			tags.Add(tag.Tag)
			_ = s.ecs.Set(entity_id, tags)
		}
	}
	s.ecs.Store[script.Timers]().Each(func(entity_id ecs.EntityID, timers *script.Timers) {
		timers.Items = nil
	})
	for _, timer_view := range snap.Timers {
		entity_id := s.entityForSource(timer_view.Entity)
		var timer_args script.Args
		if len(timer_view.ArgsJSON) > 0 {
			var raw map[string]any
			if json.Unmarshal(timer_view.ArgsJSON, &raw) == nil {

				timer_args = script.Args(raw)
			}
		}
		timer := script.Timer{
			ID: timer_view.ID, Event: timer_view.Event, Args: timer_args,
			Remaining: timer_view.Remaining, Repeat: timer_view.Repeat,
		}
		if timers, ok := s.ecs.Get[script.Timers](entity_id); ok == true {

			timers.Add(timer)
		} else {

			timers := script.Timers{}
			timers.Add(timer)
			_ = s.ecs.Set(entity_id, timers)
		}
	}
	s.applySpawnedEntities(snap.Spawned)
}

// snapshotScriptTimers captures scheduled script events by source ID.
func (s *Session) snapshotScriptTimers() []ScriptTimerView {
	if s == nil || s.ecs == nil {

		return nil
	}

	var out []ScriptTimerView
	s.ecs.Store[script.Timers]().Each(func(entity_id ecs.EntityID, timers *script.Timers) {
		source_id := s.sourceIDForEntity(entity_id)
		if source_id == "" {

			return
		}

		for _, timer := range timers.Items {
			var args_json []byte
			if timer.Args != nil {

				args_json, _ = json.Marshal(map[string]any(timer.Args))
			}

			out = append(out, ScriptTimerView{
				Entity: source_id, ID: timer.ID, Event: timer.Event,
				Remaining: timer.Remaining, Repeat: timer.Repeat, ArgsJSON: args_json,
			})
		}
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Entity != out[j].Entity {

			return out[i].Entity < out[j].Entity
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// snapshotSpawnedEntities captures runtime script-spawned prefab entities.
func (s *Session) snapshotSpawnedEntities() []SpawnedEntityView {
	if s == nil || s.ecs == nil {

		return nil
	}

	var out []SpawnedEntityView
	s.ecs.Store[components.Spawned]().Each(func(entity_id ecs.EntityID, spawned *components.Spawned) {
		source_id := s.sourceIDForEntity(entity_id)
		if source_id == "" {

			return
		}

		transform := maths.Transform{Scale: maths.V3(1, 1, 1)}
		if stored, ok := s.ecs.Get[components.Transform](entity_id); ok == true {

			transform = stored.Value
		}

		out = append(out, SpawnedEntityView{
			SourceID: source_id, Prefab: spawned.Prefab, Transform: transform,
			Properties: append([]byte(nil), spawned.Properties...),
		})
	})
	sort.Slice(out, func(i, j int) bool { return out[i].SourceID < out[j].SourceID })
	return out
}

// applySpawnedEntities synchronizes runtime-spawned prefab entities with a
// replicated snapshot, removing stale local spawns and creating/updating the
// desired set idempotently.
func (s *Session) applySpawnedEntities(views []SpawnedEntityView) {
	if s == nil || s.ecs == nil {

		return
	}

	desired := make(map[string]SpawnedEntityView, len(views))
	for _, view := range views {

		desired[view.SourceID] = view
	}

	type local_spawn struct {
		entity_id ecs.EntityID
		source_id string
	}
	var existing []local_spawn
	s.ecs.Store[components.Spawned]().Each(func(entity_id ecs.EntityID, spawned *components.Spawned) {
		existing = append(existing, local_spawn{entity_id: entity_id, source_id: s.sourceIDForEntity(entity_id)})
	})
	local_by_source := make(map[string]ecs.EntityID, len(existing))
	for _, item := range existing {
		if _, wanted := desired[item.source_id]; wanted == false {

			s.destroyReplicatedEntity(item.entity_id)
			continue
		}

		local_by_source[item.source_id] = item.entity_id
	}
	for source_id, view := range desired {
		if entity_id, ok := local_by_source[source_id]; ok == true {
			if transform, found := s.ecs.Get[components.Transform](entity_id); found == true {

				transform.Reset(view.Transform)
			}

			_ = s.ecs.Set(entity_id, components.Spawned{
				Prefab: view.Prefab, Properties: append([]byte(nil), view.Properties...),
			})
			continue
		}

		if s.levelWorld == nil || s.levelWorld.Builder == nil {

			continue
		}

		var properties any
		if len(view.Properties) > 0 {
			registry := levels.BuiltinRegistry()
			if registry.Has(view.Prefab) == true {
				decoded, err := registry.Decode(view.Prefab, json.RawMessage(view.Properties))
				if err == nil {

					properties = decoded
				}
			}
		}

		created, err := s.levelWorld.Builder.Spawn(view.Prefab, scene.Placement{
			ID: source_id, Prefab: view.Prefab, Transform: view.Transform, Properties: properties,
		})
		if err != nil || len(created) == 0 {

			continue
		}

		_ = s.ecs.Set(created[0], components.Spawned{
			Prefab: view.Prefab, Properties: append([]byte(nil), view.Properties...),
		})
	}
}

// destroyReplicatedEntity removes a spawned entity and its physics body.
func (s *Session) destroyReplicatedEntity(entity_id ecs.EntityID) {
	if collider, ok := s.ecs.Get[components.Collider](entity_id); ok == true && collider.Body != 0 && s.levelWorld != nil && s.levelWorld.Physics != nil {

		s.levelWorld.Physics.RemoveBody(collider.Body)
	}

	s.ecs.Destroy(entity_id)
}
