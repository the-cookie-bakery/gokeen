package arena

import "gokeen/game/world"
import "gokeen/levels"
import "fmt"

func sessionPlanPatch(host Host, current *levels.Level, next *levels.Level) (any, error) {

	if next != nil {

		plan, err := world.PlanPatch(host.Store(), current, next, host.Library().Resolver, host.Library().Registry)
		if err == nil {
			return plan, nil
		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("arena.SessionPlanPatch: PLAYTEST: nil level")
	}

}
