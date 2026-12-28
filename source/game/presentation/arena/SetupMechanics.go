package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/presentation"
import "gokeen/game/session"
import "fmt"
import "strings"

func SetupMechanics(renderer *vulkan.Renderer, store *assets.Store, elevators []session.ElevatorView, doors []session.DoorView, key_doors []session.KeyDoorView, pickups []session.PickupView) (*Mechanics, error) {

	mv := &Mechanics{}
	for _, e := range elevators {

		inst, err := renderer.AddSolidBoxInstance(
			[4]float32{0.28, 0.50, 0.68, 1}, [3]float32{0.025, 0.07, 0.12},
		)
		if err == nil {

			mv.elevators = append(mv.elevators, inst)
			mv.elevatorSizes = append(mv.elevatorSizes, e.Size)

		} else {
			return nil, fmt.Errorf("arena.SetupMechanics: Elevator visual %q: %w", e.ID, err)
		}

	}

	frame_color := [4]float32{0.20, 0.30, 0.46, 1}
	frame_glow := [3]float32{0.025, 0.10, 0.18}
	for _, d := range doors {

		if d.Transport == false && d.Link == "" && d.DestPos == nil {
			continue // level exits/sublevel doors have their own markers
		}
		w, h := d.Volume.X, d.Volume.Y
		if w <= 0 {
			w = 2
		}
		if h <= 0 {
			h = 3
		}
		const post, depth = float32(0.26), float32(0.32)
		right := portalRight(d.Yaw)
		up := maths.V3(0, 1, 0)
		forward := portalForward(d.Yaw)
		parts := []struct {
			local maths.Vec3
			size  maths.Vec3
		}{
			{maths.V3(-(w*0.5 + post*0.5), post*0.5, 0), maths.V3(post, h+post, depth)},
			{maths.V3(w*0.5+post*0.5, post*0.5, 0), maths.V3(post, h+post, depth)},
			{maths.V3(0, h*0.5+post*0.5, 0), maths.V3(w, post, depth)},
		}
		for _, part := range parts {

			inst, err := renderer.AddSolidBoxInstance(frame_color, frame_glow)
			if err == nil {

				center := d.Position.Add(right.Scale(part.local.X)).Add(up.Scale(part.local.Y)).Add(forward.Scale(part.local.Z))
				inst.SetTransform(basisModel(center, d.Yaw, part.size))

			} else {
				return nil, fmt.Errorf("arena.SetupMechanics: Door frame %q: %w", d.ID, err)
			}

		}

	}

	if store != nil {

		for _, kd := range key_doors {

			if kd.Card == "" {
				continue
			}
			mesh_id := assets.MeshID("shared/mesh/door/keycard_" + kd.Card)
			frame, err := presentation.AddMeshInstance(renderer, store, mesh_id)
			if err == nil {

				leaf_id := assets.MeshID("shared/mesh/door/keycard_" + kd.Card + "_leaf")
				leaf, leaf_err := presentation.AddMeshInstance(renderer, store, leaf_id)
				if leaf_err == nil {

					frame.SetTransform(maths.M4Scale(maths.Vec3{}))
					leaf.SetTransform(maths.M4Scale(maths.Vec3{}))
					mv.keyDoors = append(mv.keyDoors, keyDoorVisual{id: kd.ID, frame: frame, leaf: leaf, open: kd.Open})

				} else {
					return nil, fmt.Errorf("arena.SetupMechanics: Keycard door leaf %q: %w", kd.ID, leaf_err)
				}

			} else {
				return nil, fmt.Errorf("arena.SetupMechanics: Keycard door %q: %w", kd.ID, err)
			}

		}
		for i, p := range pickups {

			item := strings.ToLower(strings.TrimSpace(p.Item))
			if p.Card != "" {
				item = "keycard_" + p.Card
			} else if item == "pogo" {
				item = "pogostick"
			} else if item == "bear" {
				item = "teddy"
			}
			mesh_id := assets.MeshID("shared/mesh/item/" + item)
			mesh, mesh_err := store.Mesh(mesh_id)
			if mesh_err != nil {
				// Script-defined score pickups may not have a model.
				continue
			}
			inst, err := presentation.AddMeshInstance(renderer, store, mesh_id)
			if err == nil {

				inst.SetTransform(maths.M4Scale(maths.Vec3{}))
				mv.pickups = append(mv.pickups, pickupVisual{
					id: p.ID, inst: inst, fit: pickupFit(mesh), position: p.Position, phase: float32(i) * 0.73, collected: p.Collected,
				})

			} else {
				return nil, fmt.Errorf("arena.SetupMechanics: Pickup %q: %w", p.ID, err)
			}

		}

	}
	return mv, nil

}
