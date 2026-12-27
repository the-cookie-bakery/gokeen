package presentation

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/render"

// appendMeshDraws adds one mesh instance's submeshes to the scene draw list.
func appendMeshDraws(scene *render.Scene, mesh assets.Mesh, model maths.Mat4) {
	for _, submesh := range mesh.Submeshes {

		if submesh.IndexCount == 0 {

			continue
		}

		scene.Draws = append(scene.Draws, render.Draw{
			Mesh:       render.MeshID(mesh.ID),
			Material:   render.MaterialID(submesh.Material),
			IndexStart: submesh.IndexStart,
			IndexCount: submesh.IndexCount,
			Model:      model,
		})

	}
}
