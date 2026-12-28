package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"

// Fit each spinning pickup inside one tile, including the vertical bob.
// The gun's hand attachment and the legacy key retain their authored origins.
func pickupFit(mesh assets.Mesh) maths.Mat4 {

	center := mesh.Bounds.Center()
	extent := float32(.001)
	for _, vertex := range mesh.Vertices {

		point := vertex.Position.Sub(center)
		point.Y = 0
		extent = max(extent, point.Length()/.49)

	}
	scale := 1 / max(extent, mesh.Bounds.Extents().Y/.47)
	return maths.M4Scale(maths.V3(scale, scale, scale)).Mul(maths.M4Translate(center.Scale(-1)))

}
