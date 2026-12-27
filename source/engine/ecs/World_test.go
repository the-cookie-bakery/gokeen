package ecs

import "testing"

type testPosition struct {
	X float32
}

func TestWorld_CreateDestroyGeneration(t *testing.T) {

	world := NewWorld()
	first := world.Create()
	if world.Alive(first) == false {
		t.Fatal("new entity should be alive")
	}
	if err := world.Set(first, testPosition{X: 2}); err != nil {
		t.Fatal(err)
	}
	value, ok := world.Get[testPosition](first)
	if ok == false || value.X != 2 {
		t.Fatalf("unexpected component: %+v %v", value, ok)
	}
	world.Destroy(first)
	if world.Alive(first) == true {
		t.Fatal("destroyed entity should be dead")
	}
	second := world.Create()
	if second.Index() != first.Index() {
		t.Fatal("freed slot should be reused")
	}
	if second.Generation() == first.Generation() {
		t.Fatal("reused slot must increment generation")
	}
	if world.Alive(first) == true {
		t.Fatal("stale handle must not be alive after reuse")
	}

}

func TestCommandQueue_Apply(t *testing.T) {

	world := NewWorld()
	first := world.Create()
	queue := NewCommandQueue()
	queue.Push(CommandFunc(func(w *World) {
		w.Destroy(first)
	}))
	second := world.Create()
	queue.Push(CommandFunc(func(w *World) {
		_ = w.Set(second, testPosition{X: 3})
	}))
	queue.Apply(world)
	if world.Alive(first) == true {
		t.Fatal("queued destroy did not run")
	}
	if value, ok := world.Get[testPosition](second); ok == false || value.X != 3 {
		t.Fatal("queued set did not run")
	}

}

type orderSystem struct {
	name  string
	order int
	seen  *[]string
}

func (s *orderSystem) Name() string { return s.name }

func (s *orderSystem) Order() int { return s.order }

func (s *orderSystem) Step(world *World, dt float32) error {

	_ = world
	_ = dt
	*s.seen = append(*s.seen, s.name)
	return nil

}

func TestScheduler_Order(t *testing.T) {

	var seen []string
	scheduler := NewScheduler()
	scheduler.Add(&orderSystem{name: "late", order: 5, seen: &seen})
	scheduler.Add(&orderSystem{name: "early", order: 1, seen: &seen})
	world := NewWorld()
	if err := scheduler.Step(world, 0.1); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0] != "early" || seen[1] != "late" {
		t.Fatalf("unexpected order: %v", seen)
	}

}
