package elderagent

import "gokeen/levels"

// ScriptedConfig drives a deterministic end-to-end test brain: plan a bridge
// with find_path, commit its tiles, conjure one item on an added floor, and
// create one decorative showcase entity.
type ScriptedConfig struct {
	From           levels.Vec3
	To             levels.Vec3
	Item           string
	EntityPosition levels.Vec3
	ShowcaseKind   string
	ShowcaseState  string
	MaxPlacements  int
	ActionDelay    float32
}
