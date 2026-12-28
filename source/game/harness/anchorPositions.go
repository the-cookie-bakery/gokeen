package gameharness

import "gokeen/levels"

func anchorPositions(level *levels.Level) []levels.Vec3 {

	anchors := make([]levels.Vec3, 0, 1+len(level.Entities))
	anchors = append(anchors, level.Spawn.Position)
	for _, entity := range level.Entities {
		anchors = append(anchors, entity.Transform.Position)
	}
	return anchors

}
