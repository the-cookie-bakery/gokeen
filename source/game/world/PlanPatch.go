package world

import "gokeen/assets"
import "gokeen/levels"
import "fmt"
import "sort"

// PlanPatch validates next and diffs it against current by authored object ID.
// No world state is mutated; invalid patches fail before ApplyPatch is called.
func PlanPatch(store *assets.Store, current *levels.Level, next *levels.Level, resolver levels.AssetResolver, registry *levels.Registry) (*PatchPlan, error) {

	if (current == nil || next == nil) == false {

		if registry == nil {

			registry = levels.BuiltinRegistry()
		}

		copy_level := *next
		if err := copy_level.Validate(resolver, registry); err == nil {

			scripts_engine, err := BuildScriptEngine(next)
			if err == nil {

				current_records, _, err := placementRecords(current)
				if err == nil {

					next_records, next_placements, err := placementRecords(next)
					if err == nil {

						plan := &PatchPlan{
							Current: current, Next: next, Scripts: scripts_engine,
							placements: next_placements, entityScripts: make(map[string]string),
						}
						for _, entity := range next.Entities {
							if entity.Script != "" {

								plan.entityScripts[entity.ID] = entity.Script
							}
						}

						for id, record := range next_records {

							previous, exists := current_records[id]
							if exists == false {

								plan.Added = append(plan.Added, id)
								if record.static == true {

									plan.StaticChanged = true
								}
								continue

							}

							if record.canonical == previous.canonical {

								continue
							}

							if record.static == true || previous.static == true {

								plan.StaticChanged = true
								plan.Updated = append(plan.Updated, id)
								continue

							}

							if record.placement.Prefab == previous.placement.Prefab && record.propsJSON == previous.propsJSON {

								plan.Moved = append(plan.Moved, id)
								continue

							}

							plan.Updated = append(plan.Updated, id)

						}

						for id, previous := range current_records {
							if _, exists := next_records[id]; exists == false {

								plan.Removed = append(plan.Removed, id)
								if previous.static == true {

									plan.StaticChanged = true
								}

							}
						}

						sort.Strings(plan.Added)
						sort.Strings(plan.Moved)
						sort.Strings(plan.Updated)
						sort.Strings(plan.Removed)

						if plan.StaticChanged == true {

							if store != nil {

								static_mesh, err := BuildStaticMesh(store, next)
								if err == nil {
									plan.StaticMesh = static_mesh
								} else {
									return nil, err
								}

							} else {
								return nil, fmt.Errorf("world.PlanPatch: WORLD: static geometry changed without an asset store")
							}

						}

						return plan, nil

					} else {
						return nil, err
					}

				} else {
					return nil, err
				}

			} else {
				return nil, err
			}

		} else {
			return nil, fmt.Errorf("world.PlanPatch: WORLD: validate patch level: %w", err)
		}

	} else {
		return nil, fmt.Errorf("world.PlanPatch: WORLD: nil level in patch")
	}

}
