package world

import "gokeen/engine/scene"

type placementRecord struct {
	placement scene.Placement
	canonical string
	propsJSON string
	static    bool
}
