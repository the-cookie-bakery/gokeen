package session

import "gokeen/assets"
import "gokeen/game/world"
import "gokeen/levels"

// PatchLevel atomically validates and applies a level document update to the
// running authoritative session and its ECS/physics world. Unchanged entities
// keep their runtime components; changed entities are rebuilt. Invalid patches
// leave the session untouched.
func (s *Session) PatchLevel(store *assets.Store, resolver levels.AssetResolver, registry *levels.Registry, next *levels.Level) (world.PatchResult, error) {
	var result world.PatchResult
	if s == nil || s.levelWorld == nil || next == nil {

		return result, nil
	}

	plan, err := world.PlanPatch(store, s.levelWorld.Level, next, resolver, registry)
	if err != nil {

		return result, err
	}

	result, err = s.levelWorld.ApplyPatch(plan)
	if err != nil {

		return result, err
	}

	s.LevelID = next.ID
	s.Mode = next.EffectiveMode()
	if next.Rules != nil {

		s.Rules = *next.Rules
	}

	if s.scriptSystem != nil {

		s.scriptSystem.Engine = s.levelWorld.Scripts
	}

	if err := s.configureLevelEntities(next, ""); err != nil {

		return result, err
	}

	if err := s.configureKeenMechanics(next); err != nil {

		return result, err
	}

	return result, nil
}
