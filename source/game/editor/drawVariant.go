package editor

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/ui"

// drawVariant projects the authored silhouette for the sidebar and placement ghost.
func drawVariant(b *ui.Batch, mesh assets.Mesh, color ui.Color, alpha float32, project func(maths.Vec3) (float32, float32, bool)) {

	points := make([][2]float32, len(mesh.Vertices))
	visible := make([]bool, len(points))
	for i, v := range mesh.Vertices {
		points[i][0], points[i][1], visible[i] = project(v.Position)
	}
	for i := 0; i+2 < len(mesh.Indices); i += 3 {

		a, c, d := mesh.Indices[i], mesh.Indices[i+1], mesh.Indices[i+2]
		if visible[a] && visible[c] && visible[d] {

			p, q, r := points[a], points[c], points[d]
			if (q[0]-p[0])*(r[1]-p[1]) >= (q[1]-p[1])*(r[0]-p[0]) {
				continue
			}
			n := mesh.Vertices[a].Normal
			shade := .72 + .24*n.Y - .12*n.X
			b.Quad(p, q, r, r, ui.RGBA(color.R*shade, color.G*shade, color.B*shade, alpha))

		}

	}

}
