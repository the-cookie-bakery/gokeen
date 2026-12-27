package arena

import "gokeen/game/session"

type pendingInput struct {
	seq uint32
	cmd session.Command
	dt  float32
}
