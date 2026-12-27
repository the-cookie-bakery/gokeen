package arena

import "gokeen/assets"

// buildSlotMesh extracts one slot's geometry into a standalone indexed mesh.
func buildSlotMesh(builder *meshBuilder, slot Slot, id assets.MeshID, name string) (assets.Mesh, bool, error) {

	if builder != nil {

		g, ok := builder.slots[slot]
		if (ok == false || len(g.indices) == 0) == false {

			mesh := assets.Mesh{ID: id, Name: name}
			mesh.Vertices = append(mesh.Vertices, g.verts...)
			mesh.Indices = append(mesh.Indices, g.indices...)
			mesh.Submeshes = []assets.Submesh{{
				Material:   MaterialID(slot),
				IndexStart: 0,
				IndexCount: uint32(len(mesh.Indices)),
			}}
			mesh.Bounds = meshBounds(mesh.Vertices)
			return mesh, true, nil

		} else {
			return assets.Mesh{}, false, nil
		}

	} else {
		return assets.Mesh{}, false, nil
	}

}
