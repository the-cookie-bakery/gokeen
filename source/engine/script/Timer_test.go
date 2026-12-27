package script

import "gokeen/engine/ecs"
import "testing"

type countAction struct{ count int }

func (a *countAction) Name() string { return "count" }

func (a *countAction) Execute(ctx Context, args Args) error {

	a.count++
	return nil

}

func TestSystem_TimersFireRepeatAndRemove(t *testing.T) {

	engine := NewEngine()
	counter := &countAction{}
	if err := engine.RegisterAction(counter); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.LoadModule([]byte(`{"id":"timer_mod","rules":[{"event":"delayed","actions":[{"action":"count"}]}]}`)); err != nil {
		t.Fatal(err)
	}
	world := ecs.NewWorld()
	entity := world.Create()
	_ = world.Set(entity, Component{Module: "timer_mod", Enabled: true})
	_ = world.Set(entity, Timers{Items: []Timer{
		{ID: "once", Event: "delayed", Remaining: 0.1},
		{ID: "repeat", Event: "delayed", Remaining: 0.1, Repeat: 0.2},
	}})
	system := &System{Engine: engine}
	if err := system.Step(world, 0.05); err != nil {
		t.Fatal(err)
	}
	if counter.count != 0 {
		t.Fatalf("timer fired too early: %d", counter.count)
	}
	if err := system.Step(world, 0.06); err != nil {
		t.Fatal(err)
	}
	if counter.count != 2 {
		t.Fatalf("due timers = %d, want 2", counter.count)
	}
	timers, _ := world.Get[Timers](entity)
	if len(timers.Items) != 1 || timers.Items[0].ID != "repeat" {
		t.Fatalf("remaining timers = %+v", timers.Items)
	}
	if err := system.Step(world, 0.21); err != nil {
		t.Fatal(err)
	}
	if counter.count != 3 {
		t.Fatalf("repeat timer count = %d, want 3", counter.count)
	}

}
