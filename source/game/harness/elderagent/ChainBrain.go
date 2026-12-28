package elderagent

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
