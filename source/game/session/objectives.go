package session

import "gokeen/engine/ecs"
import "gokeen/game/components"

// ObjectiveView is a read-only objective state for HUD and presentation.
type ObjectiveView struct {
	ID          string
	Description string
	Shared      bool
	Completed   bool
}

// DefineObjective registers an objective component entity if not present.
func (s *Session) DefineObjective(id, description string, shared bool) ecs.EntityID {
	if s == nil || id == "" {

		return 0
	}

	if s.ecs == nil {

		s.ecs = ecs.NewWorld()
	}

	if s.objectiveEntities == nil {

		s.objectiveEntities = make(map[string]ecs.EntityID)
	}

	if existing, ok := s.objectiveEntities[id]; ok == true {
		return existing
	}

	entity_id := s.ecs.Create()
	s.objectiveEntities[id] = entity_id
	completed := s.objectives != nil && s.objectives[id] == true
	_ = s.ecs.Set(entity_id, components.Objective{
		ID: id, Description: description, Shared: shared, Completed: completed,
	})
	if completed == false && description != "" {

		// Keep order of defined objectives stable when queried.
	}
	return entity_id
}

// Objectives returns all level objectives with runtime completion state.
func (s *Session) Objectives() []ObjectiveView {
	if s == nil || s.ecs == nil {

		return nil
	}

	var out []ObjectiveView
	s.ecs.Store[components.Objective]().Each(func(entity_id ecs.EntityID, objective *components.Objective) {
		completed := objective.Completed
		if s.objectives != nil && s.objectives[objective.ID] {

			completed = true
		}
		out = append(out, ObjectiveView{
			ID: objective.ID, Description: objective.Description,
			Shared: objective.Shared, Completed: completed,
		})
	})
	return out
}
