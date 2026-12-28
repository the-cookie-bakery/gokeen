package gameharness

import "gokeen/levels"

func reconstruct(item *planItem) rawPlan {

	var chain []*planItem
	for current := item; current != nil && current.parent != nil; current = current.parent {
		chain = append(chain, current)
	}
	result := rawPlan{found: true}
	for i := len(chain) - 1; i >= 0; i-- {

		step := chain[i]
		result.steps = append(result.steps, PathStep{
			Action: step.action,
			To:     levels.Vec3{float32(step.node.X), float32(step.node.Y), float32(step.node.Z)},
		})
		if len(step.placementsAdded) > 0 {
			result.placements = append(result.placements, step.placementsAdded...)
		}

	}
	return result

}
