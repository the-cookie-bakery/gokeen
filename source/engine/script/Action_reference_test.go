package script

import "testing"

type captureAction struct {
	last Args
}

func (a *captureAction) Name() string {
	return "capture"
}

func (a *captureAction) Execute(ctx Context, args Args) error {

	_ = ctx
	a.last = args
	return nil

}

func TestEngine_ResolveArgumentReferences(t *testing.T) {

	engine := NewEngine()
	capture := &captureAction{}
	if err := engine.RegisterAction(capture); err != nil {
		t.Fatal(err)
	}
	module := []byte(`{"id":"refs","rules":[{"event":"evt","actions":[{"action":"capture","args":{"id":"$actor_id","label":"hit ${actor_id} for $amount","typed":"$amount"}}]}]}`)
	if _, err := engine.LoadModule(module); err != nil {
		t.Fatal(err)
	}
	execution := NewExecution(nil, nil, nil, nil, 0)
	if err := engine.Run(execution, "refs", "evt", Args{"actor_id": "actor:7", "amount": float64(25)}); err != nil {
		t.Fatal(err)
	}
	if capture.last.String("id", "") != "actor:7" {
		t.Fatalf("typed ref id = %q", capture.last.String("id", ""))
	}
	if capture.last.String("label", "") != "hit actor:7 for 25" {
		t.Fatalf("inline ref label = %q", capture.last.String("label", ""))
	}
	if capture.last.Int("typed", 0) != 25 {
		t.Fatalf("typed numeric ref = %v", capture.last["typed"])
	}

}
