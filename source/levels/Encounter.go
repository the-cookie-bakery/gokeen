package levels

import "fmt"

// Encounter waves reference authored enemy spawn IDs. A spawn may be reused
// across waves, but never twice within one wave.
type Encounter struct {
	Start Vec3       `json:"start"`
	Size  Vec3       `json:"size"`
	Gate  string     `json:"gate"`
	Waves [][]string `json:"waves"`
}

func (e *Encounter) Validate(types map[string]string) error {

	for _, size := range e.Size {
		if size <= 0 {
			return fmt.Errorf("levels.Encounter.Validate: Invalid encounter size")
		}
	}
	for _, wave := range e.Waves {

		seen := make(map[string]bool)
		for _, id := range wave {

			switch types[id] {

			case "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn":
				if seen[id] == false {
					seen[id] = true
				} else {
					return fmt.Errorf("levels.Encounter.Validate: Duplicate spawn %q in wave", id)
				}

			default:
				return fmt.Errorf("levels.Encounter.Validate: Invalid encounter spawn %q", id)

			}

		}

		if len(wave) == 0 {
			return fmt.Errorf("levels.Encounter.Validate: Empty encounter wave")
		}

	}
	if types[e.Gate] != "key_door" || len(e.Waves) == 0 || GridVec3World(e.Start) == false || GridVec3World(e.Size) == false {
		return fmt.Errorf("levels.Encounter.Validate: Invalid encounter gate, trigger or waves")
	} else {
		return nil
	}

}
