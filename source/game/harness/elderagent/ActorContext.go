// Package elderagent connects a decision source for one Elder actor to the
// public world harness. The agent has no overlay, ECS, physics, or adapter
// references: reads and writes go through the same harness service and policy
// available to any other tool caller.
package elderagent

import maths "gokeen/engine/mathematics"
import "errors"

// ErrBrainDone tells the agent that no further world writes are planned.
var ErrBrainDone = errors.New("elderagent: brain finished")

// ErrNotReady asks the host to poll the same brain again on a later tick.
var ErrNotReady = errors.New("elderagent: brain not ready")

// ActorContext is the minimal live character state supplied to a decision
// source. It contains no world mutation handles.
type ActorContext struct {
	Position maths.Vec3
	Yaw      float32
	Grounded bool
	HasGoal  bool
	Time     float32
	Tick     uint64
}

type pendingAgentWrite struct {
	request WriteRequest
	readyAt float32
}
