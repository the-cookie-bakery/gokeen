package arena

import (
	"fmt"
	"strings"

	"gokeen/assets"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/renderers/vulkan"
	"gokeen/game/presentation"
	"gokeen/game/session"
)

// AddPickups appends visuals for pickup IDs not already represented in the
// mechanics visual list. It does not upload or reset the render scene, actors,
// doors, or any authored GPU resources, so spawning one overlay pickup is a
// small incremental draw-instance addition.
func (mv *Mechanics) AddPickups(renderer *vulkan.Renderer, store *assets.Store, pickups []session.PickupView) error {
	if mv == nil || renderer == nil || store == nil {
		return nil
	}
	existing := make(map[string]bool, len(mv.pickups))
	for _, visual := range mv.pickups {
		existing[visual.id] = true
	}
	for _, pickup := range pickups {
		if existing[pickup.ID] {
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
		if err != nil {
			return fmt.Errorf("arena.Mechanics.AddPickups: Pickup %q: %w", pickup.ID, err)
		}
		instance.SetTransform(maths.M4Scale(maths.Vec3{}))
		mv.pickups = append(mv.pickups, pickupVisual{
			id: pickup.ID, inst: instance, fit: pickupFit(mesh), position: pickup.Position,
			phase: float32(len(mv.pickups)) * 0.73, collected: pickup.Collected,
		})
		existing[pickup.ID] = true
	}
	return nil
}
