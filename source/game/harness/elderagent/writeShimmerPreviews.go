package elderagent

import maths "gokeen/engine/mathematics"
import gameharness "gokeen/game/harness"
import "gokeen/harness"
import "encoding/json"

func writeShimmerPreviews(operations []harness.Operation) []ShimmerPreview {

	previews := make([]ShimmerPreview, 0, len(operations))
	for _, operation := range operations {
		switch operation.Kind {

		case gameharness.OpPlaceTile:
			var payload gameharness.TilePayload
			if json.Unmarshal(operation.Payload, &payload) == nil {
				previews = append(previews, ShimmerPreview{
					Center: maths.V3(payload.Position[0]+0.5, payload.Position[1]+0.5, payload.Position[2]+0.5),
					Size:   maths.V3(1, 1, 1), Yaw: payload.Rotation[1] * maths.DegToRad,
				})
			}

		case gameharness.OpSpawnItem:
			var payload gameharness.ItemPayload
			if json.Unmarshal(operation.Payload, &payload) == nil {
				previews = append(previews, ShimmerPreview{
					Center: maths.V3(payload.Position[0], payload.Position[1]+0.5, payload.Position[2]),
					Size:   maths.V3(1, 1, 1),
				})
			}

		case gameharness.OpCreateEntity:
			var payload gameharness.EntityPayload
			if json.Unmarshal(operation.Payload, &payload) == nil {
				// Showcase characters occupy roughly 1x2x1 metres from feet.
				previews = append(previews, ShimmerPreview{
					Center: maths.V3(payload.Position[0], payload.Position[1]+1.0, payload.Position[2]),
					Size:   maths.V3(1, 2, 1), Yaw: payload.Rotation[1] * maths.DegToRad,
				})
			}

		}
	}
	return previews

}
