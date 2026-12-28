package elderagent

import (
	"errors"

	"gokeen/harness"
)

// ChainBrain runs brains in order. A brain that returns ErrBrainDone hands
// control to the next one; ErrNotReady leaves control with the current brain.
type ChainBrain struct {
	brains []Brain
	index  int
}

// NewChainBrain builds a sequential decision source.
func NewChainBrain(brains ...Brain) *ChainBrain {
	out := make([]Brain, 0, len(brains))
	for _, brain := range brains {
		if brain != nil {
			out = append(out, brain)
		}
	}
	return &ChainBrain{brains: out}
}

// Next implements Brain.
func (c *ChainBrain) Next(service *harness.Service, principal harness.Principal, context ActorContext) (WriteRequest, error) {
	for c.index < len(c.brains) {
		request, err := c.brains[c.index].Next(service, principal, context)
		if errors.Is(err, ErrBrainDone) {
			c.index++
			continue
		}
		return request, err
	}
	return WriteRequest{}, ErrBrainDone
}

// Result implements Brain and forwards to the brain that produced the request.
func (c *ChainBrain) Result(request WriteRequest, result harness.Result) {
	if c.index < len(c.brains) {
		c.brains[c.index].Result(request, result)
	}
}
