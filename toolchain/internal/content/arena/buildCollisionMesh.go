package arena

import "gokeen/assets"

// buildCollisionMesh concatenates all collidable slots into one runtime mesh.
func buildCollisionMesh(builder *meshBuilder, id assets.MeshID) (assets.Mesh, error) {

	collision := assets.Mesh{ID: id, Name: "arena collision"}
	if builder != nil {

		for _, slot := range MaterialOrder() {

			g, ok := builder.slots[slot]
			if ok == false || len(g.indices) == 0 {
				continue
			}
			base := uint32(len(collision.Vertices))
			collision.Vertices = append(collision.Vertices, g.verts...)
			start := uint32(len(collision.Indices))
			for _, idx := range g.indices {
				collision.Indices = append(collision.Indices, idx+base)
			}
			collision.Submeshes = append(collision.Submeshes, assets.Submesh{
				Material:   MaterialID(slot),
				IndexStart: start,
				IndexCount: uint32(len(g.indices)),
			})

		}
		collision.Bounds = meshBounds(collision.Vertices)
		return collision, nil

	} else {
		return collision, nil
	}

}
