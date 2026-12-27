package session

// ApplyActorState copies saved actor snapshots onto matching runtime actors and
// refreshes their ECS components. Used when rebuilding a live playtest scene.
func (s *Session) ApplyActorState(actors []Actor) {
	if s == nil {

		return
	}

	for _, snapshot := range actors {
		actor := s.Actor(snapshot.ID)
		if actor == nil {

			continue
		}

		*actor = snapshot
		if _, ok := s.ActorEntity(actor.ID); ok == true {
			s.syncActorEntity(actor)
		}
	}
}

// ApplyPlayerLoadout sets a human slot's carry-over loadout and refreshes ECS.
func (s *Session) ApplyPlayerLoadout(slot, health, ammo int, pogo bool, keys uint8) {
	if s == nil {

		return
	}

	actor := s.ActorByOwner(slot)
	if actor == nil {

		return
	}

	if health > 0 {
		if health > actor.MaxHealth {

			health = actor.MaxHealth
		}
		actor.Health = health
	}
	if ammo > 0 {

		actor.Ammo = ammo
	}
	actor.PogoEnabled = pogo
	actor.Keys = keys
	if _, ok := s.ActorEntity(actor.ID); ok == true {
		s.syncActorEntity(actor)
	}
}

// SetTeamScore sets the authoritative score for a team.
func (s *Session) SetTeamScore(team Team, score int) {
	if s == nil || int(team) >= len(s.score) || score < 0 {

		return
	}

	s.score[team] = score
}
