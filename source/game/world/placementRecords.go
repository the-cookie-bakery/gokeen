package world

import "gokeen/engine/scene"
import "gokeen/levels"
import "encoding/json"
import "fmt"

// placementRecords maps authored object IDs to their generic placements and
// canonical comparison keys.
func placementRecords(level *levels.Level) (map[string]placementRecord, map[string]scene.Placement, error) {

	definition, err := levelDefinition(level)
	if err == nil {

		records := make(map[string]placementRecord, len(definition.Placements))
		placements := make(map[string]scene.Placement, len(definition.Placements))
		for _, placement := range definition.Placements {

			props_json, err := json.Marshal(placement.Properties)
			if err == nil {

				canonical_data, err := json.Marshal(struct {
					Prefab     string
					Transform  any
					Properties json.RawMessage
				}{
					Prefab: placement.Prefab, Transform: placement.Transform, Properties: props_json,
				})
				if err == nil {

					records[placement.ID] = placementRecord{
						placement: placement,
						canonical: string(canonical_data),
						propsJSON: string(props_json),
						static:    placement.Prefab == "geometry" || placement.Prefab == "tile",
					}
					placements[placement.ID] = placement

				} else {
					return nil, nil, err
				}

			} else {
				return nil, nil, fmt.Errorf("world.PlacementRecords: WORLD: marshal placement %q properties: %w", placement.ID, err)
			}

		}
		return records, placements, nil

	} else {
		return nil, nil, err
	}

}
