package arena

import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"

type keyDoorVisual struct {
	id      string
	frame   *vulkan.MeshInstance
	leaf    *vulkan.MeshInstance
	open    bool
	openT   float32
	hasSize bool
}

type pickupVisual struct {
	id        string
	inst      *vulkan.MeshInstance
	fit       maths.Mat4
	position  maths.Vec3
	phase     float32
	collected bool
}

type Mechanics struct {
	elevators        []*vulkan.MeshInstance
	elevatorSizes    []maths.Vec3
	keyDoors         []keyDoorVisual
	pickups          []pickupVisual
	time             float32
	portalsAvailable int
}

const (
	// The renderer can recurse until the shared view budget is exhausted. This
	// allows a single nested portal chain to use all 12 available view targets.
	portalMaxDepth = 12
	portalMaxViews = 12
	portalFar      = float32(250)
)
