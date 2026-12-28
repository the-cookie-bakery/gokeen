package campaign

import "gokeen/game/session"
import "encoding/json"
import "os"
import "path/filepath"
import "sync"

// State guards campaign progress and persistence.
type State struct {
	mutex    sync.Mutex
	Progress Progress
	path     string
}

// NewState creates a campaign state with the supplied progress and path.
func NewState(progress Progress, path string) *State {

	if progress.Health <= 0 {

		progress.Health = 100
	}

	if progress.Lives <= 0 && progress.CampaignID == "" {

		progress.Lives = 3
	}

	return &State{Progress: progress, path: path}

}

// Save persists campaign progress atomically when a path is configured.
func (s *State) Save() error {

	if s != nil {

		s.mutex.Lock()
		defer s.mutex.Unlock()
		if s.path != "" {

			mkdir_err := os.MkdirAll(filepath.Dir(s.path), 0o755)
			if mkdir_err == nil {

				data, marshal_err := json.MarshalIndent(s.Progress, "", "\t")
				if marshal_err == nil {

					data = append(data, '\n')
					temp, create_err := os.CreateTemp(filepath.Dir(s.path), ".campaign-*")
					if create_err == nil {

						defer os.Remove(temp.Name())
						_, write_err := temp.Write(data)
						close_err := temp.Close()
						if write_err == nil && close_err == nil {
							return os.Rename(temp.Name(), s.path)
						} else if write_err != nil {
							return write_err
						} else {
							return close_err
						}

					} else {
						return create_err
					}

				}

				return marshal_err

			}

			return mkdir_err

		}

	}

	return nil

}

// ApplyToSession applies carried health/ammo/score/pogo/keys to a session.
func (s *State) ApplyToSession(sim *session.Session) {

	if s == nil || sim == nil {

		return
	}

	s.mutex.Lock()
	progress := s.Progress
	s.mutex.Unlock()
	sim.ApplyPlayerLoadout(0, progress.Health, progress.Ammo, progress.PogoEnabled, progress.Keys)
	sim.SetTeamScore(session.TeamKeen, progress.Score)

}

// CaptureFromSession records carry-over state from a session.
func (s *State) CaptureFromSession(sim *session.Session) {

	if s == nil || sim == nil {

		return
	}

	actor := sim.ActorByOwner(0)
	if actor == nil {

		return
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	if actor.Health > 0 {

		s.Progress.Health = actor.Health
	}

	if actor.Ammo >= 0 && sim.Rules.AmmoMode != "disabled" {

		s.Progress.Ammo = actor.Ammo
	}

	s.Progress.Score = sim.Score(session.TeamKeen)
	s.Progress.PogoEnabled = actor.PogoEnabled
	s.Progress.Keys = actor.Keys
	s.Progress.LevelID = string(sim.LevelID)
	s.Progress.Objectives = sim.CompletedObjectives()

}

// StartLevel records the current campaign level.
func (s *State) StartLevel(level_id string) {

	if s == nil {

		return
	}

	s.mutex.Lock()
	if s.Progress.LevelID != level_id {
		s.Progress.PogoEnabled = false
	}
	s.Progress.LevelID = level_id
	s.mutex.Unlock()

}

// CompleteLevel records level completion and advances to next when provided,
// otherwise to the next ordered level if one exists.
func (s *State) CompleteLevel(level_id string, next string) {

	if s == nil {

		return
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	if level_id != "" {

		already := false
		for _, completed := range s.Progress.CompletedLevels {

			if completed == level_id {

				already = true
				break

			}
		}
		if already == false {

			s.Progress.CompletedLevels = append(s.Progress.CompletedLevels, level_id)
		}

	}

	if next == "" {

		for i, candidate := range s.Progress.Order {

			if candidate == level_id && i+1 < len(s.Progress.Order) {

				next = s.Progress.Order[i+1]
				break

			}
		}
	}

	s.Progress.PogoEnabled = false
	s.Progress.Keys = 0
	s.Progress.Objectives = nil
	if next == "" {

		s.Progress.CampaignComplete = true
		s.Progress.LevelID = ""
		return

	}

	s.Progress.LevelID = next

}

// LoseLife decrements remaining lives.
func (s *State) LoseLife() {

	if s == nil {

		return
	}

	s.mutex.Lock()
	if s.Progress.Lives > 0 {

		s.Progress.Lives--
	}

	s.mutex.Unlock()

}

// Snapshot returns a copy of the current progress.
func (s *State) Snapshot() Progress {

	if s == nil {

		return DefaultProgress()
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	out := s.Progress
	out.Order = append([]string(nil), s.Progress.Order...)
	out.CompletedLevels = append([]string(nil), s.Progress.CompletedLevels...)
	out.Objectives = append([]string(nil), s.Progress.Objectives...)
	return out

}
