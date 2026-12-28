// Package elderagent connects a decision source for one Elder actor to the
// public world harness. The agent has no overlay, ECS, physics, or adapter
// references: reads and writes go through the same harness service and policy
// available to any other tool caller.
package elderagent

import (
	"encoding/json"
	"errors"
	"fmt"

	maths "gokeen/engine/mathematics"
	gameharness "gokeen/game/harness"
	"gokeen/game/session"
	"gokeen/harness"
)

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

// ShimmerPreview describes the world-space bounds a pending creation will
// occupy. The host renders these bounds with the portal-style shimmer material
// for the commit delay before the physical objects appear.
type ShimmerPreview struct {
	Center maths.Vec3
	Size   maths.Vec3
	Yaw    float32
}

// WriteRequest is one atomic harness write proposed by a brain. Waypoint, when
// set on a successful write, asks the session to steer/jump the Elder toward
// that newly created expansion target.
type WriteRequest struct {
	Tool       string
	Operations []harness.Operation
	Waypoint   *maths.Vec3
}

// Brain is a model-neutral decision source. Next may perform read tools through
// the supplied service, but it never commits writes itself; the agent performs
// the returned batch through the policy boundary.
type Brain interface {
	Next(service *harness.Service, principal harness.Principal, context ActorContext) (WriteRequest, error)
	Result(request WriteRequest, result harness.Result)
}

// Agent drives one Elder actor's harness writes. Update is called by the host
// loop after the fixed simulation step, so committed overlay levels are
// installed between ticks rather than during system iteration.
type Agent struct {
	service     *harness.Service
	principal   harness.Principal
	sim         *session.Session
	actorID     session.ActorID
	brain       Brain
	done        bool
	err         error
	results     []harness.Result
	requests    []WriteRequest
	commitDelay float32
	shimmer     func(previews []ShimmerPreview, duration float32)
	pending     *pendingAgentWrite
}

type pendingAgentWrite struct {
	request WriteRequest
	readyAt float32
}

// New resolves the authored neutral Elder in sim and binds it to the harness
// principal and brain.
func New(service *harness.Service, principal harness.Principal, sim *session.Session, brain Brain) (*Agent, error) {
	if service == nil {
		return nil, fmt.Errorf("elderagent.New: nil service")
	}
	if sim == nil {
		return nil, fmt.Errorf("elderagent.New: nil session")
	}
	if brain == nil {
		return nil, fmt.Errorf("elderagent.New: nil brain")
	}
	for _, actor := range sim.Actors() {
		if actor != nil && actor.Kind == session.KindVorticonElder {
			return &Agent{service: service, principal: principal, sim: sim, actorID: actor.ID, brain: brain}, nil
		}
	}
	return nil, fmt.Errorf("elderagent.New: session has no Elder actor")
}

// ActorID returns the controlled Elder actor.
func (a *Agent) ActorID() session.ActorID { return a.actorID }

// Results returns committed and rejected write results in call order.
func (a *Agent) Results() []harness.Result {
	return append([]harness.Result(nil), a.results...)
}

// Requests returns the write requests submitted by the brain.
func (a *Agent) Requests() []WriteRequest {
	return append([]WriteRequest(nil), a.requests...)
}

// Err returns a brain error, if any. ErrBrainDone is reported as nil.
func (a *Agent) Err() error {
	if errors.Is(a.err, ErrBrainDone) {
		return nil
	}
	return a.err
}

// Done reports whether the brain finished or the Elder died.
func (a *Agent) Done() bool { return a.done }

// SetCommitDelay stages successful brain requests behind a presentation delay.
// During the delay the host shimmer callback runs, and nothing is committed to
// the harness until it ends, so invisible collision/pickups never exist early.
func (a *Agent) SetCommitDelay(delay float32) {
	if a != nil {
		a.commitDelay = delay
	}
}

// SetShimmerCallback installs the presentation callback invoked when a write
// starts its commit delay. The callback receives world-space shimmer centres.
func (a *Agent) SetShimmerCallback(callback func(previews []ShimmerPreview, duration float32)) {
	if a != nil {
		a.shimmer = callback
	}
}

// Update gives the brain one opportunity to submit one atomic write. Calling
// Update after the simulation step preserves the host tick-boundary commit.
func (a *Agent) Update() (harness.Result, bool) {
	if a.done {
		return harness.Result{}, false
	}
	actor := a.actor()
	if actor == nil || actor.Alive == false {
		// Death cancels future calls immediately. No overlay rollback is issued:
		// completed transactions remain the host's responsibility and persist.
		a.done = true
		return harness.Result{}, false
	}
	context := ActorContext{
		Position: actor.Position, Yaw: actor.Yaw, Grounded: actor.Grounded,
		HasGoal: actor.ElderHasGoal, Time: a.sim.Time(), Tick: a.sim.Tick(),
	}
	if a.pending != nil {
		if a.sim.Time() < a.pending.readyAt {
			return harness.Result{}, false
		}
		request := a.pending.request
		a.pending = nil
		return a.commit(request)
	}
	request, err := a.brain.Next(a.service, a.principal, context)
	if errors.Is(err, ErrNotReady) {
		return harness.Result{}, false
	}
	if err != nil {
		a.done = true
		a.err = err
		return harness.Result{}, false
	}
	if a.commitDelay > 0 {
		if previews := writeShimmerPreviews(request.Operations); len(previews) > 0 {
			a.pending = &pendingAgentWrite{request: request, readyAt: a.sim.Time() + a.commitDelay}
			a.sim.SetElderAim(a.actorID, previews[0].Center, a.commitDelay)
			if a.shimmer != nil {
				a.shimmer(previews, a.commitDelay)
			}
			return harness.Result{}, false
		}
	}
	return a.commit(request)
}

func (a *Agent) commit(request WriteRequest) (harness.Result, bool) {
	revision := a.service.Revision()
	args, err := json.Marshal(map[string]any{
		"expected_revision": revision,
		"operations":        request.Operations,
	})
	if err != nil {
		a.done = true
		a.err = fmt.Errorf("elderagent.Update: encode %s: %w", request.Tool, err)
		return harness.Result{}, false
	}
	a.requests = append(a.requests, request)
	result := a.service.Invoke(a.principal, harness.Call{
		Tool: request.Tool, Args: args,
		IdempotencyKey: fmt.Sprintf("elder-%d-%d-%s", a.actorID, revision, request.Tool),
	})
	a.results = append(a.results, result)
	a.brain.Result(request, result)
	if result.OK {
		a.sim.StartElderRelease(a.actorID, 0.4)
	}
	if result.OK && request.Waypoint != nil {
		a.sim.SetElderGoal(a.actorID, *request.Waypoint)
	}
	return result, true
}

func (a *Agent) actor() *session.Actor {
	for _, actor := range a.sim.Actors() {
		if actor != nil && actor.ID == a.actorID {
			return actor
		}
	}
	return nil
}

func writeShimmerPreviews(operations []harness.Operation) []ShimmerPreview {
	previews := make([]ShimmerPreview, 0, len(operations))
	for _, operation := range operations {
		switch operation.Kind {
		case gameharness.OpPlaceTile:
			var payload gameharness.TilePayload
			if json.Unmarshal(operation.Payload, &payload) == nil {
				previews = append(previews, ShimmerPreview{
					Center: maths.V3(payload.Position[0]+0.5, payload.Position[1]+0.5, payload.Position[2]+0.5),
					Size:   maths.V3(1, 1, 1), Yaw: payload.Rotation[1] * maths.DegToRad,
				})
			}
		case gameharness.OpSpawnItem:
			var payload gameharness.ItemPayload
			if json.Unmarshal(operation.Payload, &payload) == nil {
				previews = append(previews, ShimmerPreview{
					Center: maths.V3(payload.Position[0], payload.Position[1]+0.5, payload.Position[2]),
					Size:   maths.V3(1, 1, 1),
				})
			}
		case gameharness.OpCreateEntity:
			var payload gameharness.EntityPayload
			if json.Unmarshal(operation.Payload, &payload) == nil {
				// Showcase characters occupy roughly 1x2x1 metres from feet.
				previews = append(previews, ShimmerPreview{
					Center: maths.V3(payload.Position[0], payload.Position[1]+1.0, payload.Position[2]),
					Size:   maths.V3(1, 2, 1), Yaw: payload.Rotation[1] * maths.DegToRad,
				})
			}
		}
	}
	return previews
}
