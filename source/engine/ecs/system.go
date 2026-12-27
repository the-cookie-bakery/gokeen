package ecs

// System is one fixed-step simulation system. Systems run in ascending Order
// and are expected to be deterministic for a given world state and dt.
type System interface {
	Name() string

	Order() int

	Step(world *World, dt float32) error
}

// Scheduler runs systems in deterministic order against a World.
type Scheduler struct {
	systems []System
}

// NewScheduler creates an empty system scheduler.
func NewScheduler() *Scheduler {
	return &Scheduler{}
}

// Add registers a system. A nil system is ignored.
func (s *Scheduler) Add(system System) {
	if s == nil || system == nil {

		return
	}

	s.systems = append(s.systems, system)
}

// Systems returns registered systems sorted by Order.
func (s *Scheduler) Systems() []System {
	if s == nil {

		return nil
	}

	return append([]System(nil), s.systems...)
}

// Step runs every registered system once in ascending priority order.
func (s *Scheduler) Step(world *World, dt float32) error {
	if s == nil {

		return nil
	}

	s.sortSystems()
	for _, system := range s.systems {
		if err := system.Step(world, dt); err != nil {

			return err
		}
	}

	return nil
}

// sortSystems orders systems by priority while preserving registration order
// for equal priorities.
func (s *Scheduler) sortSystems() {
	for i := 1; i < len(s.systems); i++ {

		current := s.systems[i]
		j := i - 1
		for j >= 0 && s.systems[j].Order() > current.Order() {

			s.systems[j+1] = s.systems[j]
			j--
		}

		s.systems[j+1] = current
	}
}
