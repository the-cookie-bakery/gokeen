package world

import "gokeen/engine/physics"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import "gokeen/levels"

// PatchPlan is a validated, immutable description of the changes needed to
// update a LevelWorld from one level snapshot to another.
type PatchPlan struct {
	Current       *levels.Level
	Next          *levels.Level
	StaticChanged bool
	StaticMesh    *physics.Mesh
	Scripts       *script.Engine
	Added         []string
	Moved         []string
	Updated       []string
	Removed       []string
	placements    map[string]scene.Placement
	entityScripts map[string]string
}
