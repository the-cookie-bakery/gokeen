package session

type Snapshot struct {
	Tick       uint64
	Time       float32
	Score      [3]int
	Winner     Team
	Actors     []Actor
	Elevators  []ElevatorView
	KeyDoors   []KeyDoorView
	Pickups    []PickupView
	Objectives []string
	Variables  []ScriptVariableView
	Tags       []ScriptTagView
	Timers     []ScriptTimerView
	Spawned    []SpawnedEntityView
	// Events is populated only by network snapshot encoding; local Snapshot()
	// callers receive events directly from Step instead.
	Events []Event
}
