package elderagent

import "gokeen/game/session"
import "gokeen/harness"
import "encoding/json"
import "errors"
import "fmt"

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

// New resolves the authored neutral Elder in sim and binds it to the harness
// principal and brain.
func New(service *harness.Service, principal harness.Principal, sim *session.Session, brain Brain) (*Agent, error) {

	if service != nil {

		if sim != nil {

			if brain != nil {

				for _, actor := range sim.Actors() {
					if actor != nil && actor.Kind == session.KindVorticonElder {
						return &Agent{service: service, principal: principal, sim: sim, actorID: actor.ID, brain: brain}, nil
					}
				}
				return nil, fmt.Errorf("elderagent.New: Session has no Elder actor")

			} else {
				return nil, fmt.Errorf("elderagent.New: Nil brain")

			}
		} else {
			return nil, fmt.Errorf("elderagent.New: Nil session")

		}
	} else {
		return nil, fmt.Errorf("elderagent.New: Nil service")
	}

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

	if errors.Is(a.err, ErrBrainDone) == false {
		return a.err
	} else {
		return nil
	}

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

	if a.done == false {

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

			if a.sim.Time() >= a.pending.readyAt {

				request := a.pending.request
				a.pending = nil

				return a.commit(request)

			} else {
				return harness.Result{}, false
			}

		}
		request, err := a.brain.Next(a.service, a.principal, context)

		if errors.Is(err, ErrNotReady) == false {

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

		} else {
			return harness.Result{}, false

		}

	} else {
		return harness.Result{}, false
	}

}

func (a *Agent) commit(request WriteRequest) (harness.Result, bool) {

	revision := a.service.Revision()
	args, err := json.Marshal(map[string]any{
		"expected_revision": revision,
		"operations":        request.Operations,
	})
	if err != nil {

		a.done = true
		a.err = fmt.Errorf("elderagent.Update: Encode %s: %w", request.Tool, err)
		return harness.Result{}, false

	}
	a.requests = append(a.requests, request)
	result := a.service.Invoke(a.principal, harness.Call{
		Tool: request.Tool, Args: args,
		IdempotencyKey: fmt.Sprintf("elder-%d-%d-%s", a.actorID, revision, request.Tool),
	})
	a.results = append(a.results, result)
	a.brain.Result(request, result)
	if result.OK == true {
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
