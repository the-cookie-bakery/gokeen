package script

import "gokeen/engine/ecs"
import "testing"

type addValueAction struct {
	entity ecs.EntityID
}

func (a *addValueAction) Name() string { return "add_value" }

func (a *addValueAction) Execute(ctx Context, args Args) error {

	amount := args.Float("amount", 1)
	ctx.Queue().Push(ecs.CommandFunc(func(world *ecs.World) {
		if value, ok := world.Get[testValue](a.entity); ok == true {
			value.Amount += amount
		}
	}))
	return nil

}

type testValue struct {
	Amount float32
}

func TestEngine_RunModule(t *testing.T) {

	engine := NewEngine()
	world := ecs.NewWorld()
	entity := world.Create()
	_ = world.Set(entity, testValue{Amount: 1})
	if err := engine.RegisterAction(&addValueAction{entity: entity}); err != nil {
		t.Fatal(err)
	}
	module_data := []byte(`{"id":"script_a","rules":[{"event":"tick","actions":[{"action":"add_value","args":{"amount":2}}]}]}`)
	if _, err := engine.LoadModule(module_data); err != nil {
		t.Fatal(err)
	}
	queue := ecs.NewCommandQueue()
	execution := NewExecution(world, queue, nil, nil, 0.5)
	if err := engine.Run(execution, "script_a", "tick", nil); err != nil {
		t.Fatal(err)
	}
	queue.Apply(world)
	value, _ := world.Get[testValue](entity)
	if value.Amount != 3 {
		t.Fatalf("amount = %v, want 3", value.Amount)
	}

}

func TestSystem_RunsScriptComponents(t *testing.T) {

	engine := NewEngine()
	world := ecs.NewWorld()
	entity := world.Create()
	_ = world.Set(entity, testValue{Amount: 0})
	_ = world.Set(entity, Component{Module: "bump", Enabled: true})
	if err := engine.RegisterAction(&addValueAction{entity: entity}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.LoadModule([]byte(`{"id":"bump","rules":[{"event":"tick","actions":[{"action":"add_value","args":{"amount":1}}]}]}`)); err != nil {
		t.Fatal(err)
	}
	system := &System{Engine: engine}
	if err := system.Step(world, 0.1); err != nil {
		t.Fatal(err)
	}
	value, _ := world.Get[testValue](entity)
	if value.Amount != 1 {
		t.Fatalf("amount = %v, want 1", value.Amount)
	}

}
