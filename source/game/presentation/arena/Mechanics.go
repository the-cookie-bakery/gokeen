package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/presentation"
import "gokeen/game/session"
import "fmt"
import "strings"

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

// AddPickups appends visuals for pickup IDs not already represented in the
// mechanics visual list. It does not upload or reset the render scene, actors,
// doors, or any authored GPU resources, so spawning one overlay pickup is a
// small incremental draw-instance addition.
func (mv *Mechanics) AddPickups(renderer *vulkan.Renderer, store *assets.Store, pickups []session.PickupView) error {

	if (mv != nil && renderer != nil) && store != nil {

		existing := make(map[string]bool, len(mv.pickups))
		for _, visual := range mv.pickups {
			existing[visual.id] = true
		}
		for _, pickup := range pickups {

			if existing[pickup.ID] == true {
				continue
			}
			item := strings.ToLower(strings.TrimSpace(pickup.Item))
			if pickup.Card != "" {
				item = "keycard_" + pickup.Card
			} else if item == "pogo" {
				item = "pogostick"
			} else if item == "bear" {
				item = "teddy"
			}
			meshID := assets.MeshID("shared/mesh/item/" + item)
			mesh, err := store.Mesh(meshID)
			if err != nil {
				// Script-defined score pickups may not have a model.
				continue
			}
			instance, err := presentation.AddMeshInstance(renderer, store, meshID)
			if err == nil {

				instance.SetTransform(maths.M4Scale(maths.Vec3{}))
				mv.pickups = append(mv.pickups, pickupVisual{
					id: pickup.ID, inst: instance, fit: pickupFit(mesh), position: pickup.Position,
					phase: float32(len(mv.pickups)) * 0.73, collected: pickup.Collected,
				})
				existing[pickup.ID] = true

			} else {
				return fmt.Errorf("arena.Mechanics.AddPickups: Pickup %q: %w", pickup.ID, err)
			}

		}
		return nil

	} else {
		return nil
	}

}
