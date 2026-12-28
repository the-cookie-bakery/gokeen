package elderagent

import "gokeen/harness"

// Brain is a model-neutral decision source. Next may perform read tools through
// the supplied service, but it never commits writes itself; the agent performs
// the returned batch through the policy boundary.
type Brain interface {
	Next(service *harness.Service, principal harness.Principal, context ActorContext) (WriteRequest, error)
	Result(request WriteRequest, result harness.Result)
}
