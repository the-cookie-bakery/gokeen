package elderagent

import maths "gokeen/engine/mathematics"
import "gokeen/harness"

// WriteRequest is one atomic harness write proposed by a brain. Waypoint, when
// set on a successful write, asks the session to steer/jump the Elder toward
// that newly created expansion target.
type WriteRequest struct {
	Tool       string
	Operations []harness.Operation
	Waypoint   *maths.Vec3
}
