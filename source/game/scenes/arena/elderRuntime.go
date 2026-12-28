package arena

import "gokeen/game/harness/elderagent"
import "gokeen/game/harness/sessionadapter"

type elderRuntime struct {
	adapter  *sessionadapter.Adapter
	agent    *elderagent.Agent
	conjurer *delayedElderConjurer
}
