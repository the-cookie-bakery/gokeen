package arena

import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"

type Mechanics struct {
	elevators        []*vulkan.MeshInstance
	elevatorSizes    []maths.Vec3
	portalsAvailable int
}

const (
	// The renderer can recurse until the shared view budget is exhausted. This
	// allows a single nested portal chain to use all 12 available view targets.
	portalMaxDepth = 12
	portalMaxViews = 12
	portalFar      = float32(250)
)
