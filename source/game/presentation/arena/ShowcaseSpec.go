package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

// ShowcaseSpec describes one decorative character placement in a showcase
// level. Showcase visuals render an actor asset and animation state without
// simulation, AI, gameplay events, or scripting.
type ShowcaseSpec struct {
	Kind     session.ActorKind
	State    string
	Position maths.Vec3
	Yaw      float32
	Phase    float32
}
