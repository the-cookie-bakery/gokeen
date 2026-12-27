package session

import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/levels"
import "testing"

type counterSystem struct {
	name  string
	order int
	count *int
}

func (s *counterSystem) Name() string {
	return s.name
}

func (s *counterSystem) Order() int {
	return s.order
}

func (s *counterSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	_ = dt
	*s.count++
	return nil

}

func TestSession_AddSystem(t *testing.T) {

	level := testLevel([]levels.EntitySpec{
		entity("keen_1", "keen_spawn", [3]float32{0, 0, 0}, 0, levels.SpawnProps{Slot: 1}),
	})
	sim, err := NewFromLevel(level, physics.NewMesh(nil), Config{
		Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}},
	})
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	sim.AddSystem(&counterSystem{name: "counter", order: 95, count: &count})
	sim.Step(1.0 / 120.0)
	if count != 1 {
		t.Fatalf("custom system ran %d times, want 1", count)
	}

}
