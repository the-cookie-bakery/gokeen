package levels

import "gokeen/assets"
import maths "gokeen/engine/mathematics"

// Keep each packed material and rotate around the centre of the grid cell.
// Hazard meshes have no lightmap: UV1 holds the mesh.vert animation tag and
// local height (or signed distance from the hinge for the two shell valves).
func addPackedTileMesh(groups map[assets.MaterialID]*tileGeo, mesh assets.Mesh, tile TileSpec, neighbors TileNeighbors) {

	center := tile.Position.Vector().Add(maths.V3(.5, 0, .5))
	rotation := (Euler{0, tile.Rotation[1], 0}).Quaternion()
	cube := tile.Variant == "mars_rock" || tile.Variant == "mars_rock_top" || tile.Variant == "ice_solid"
	for _, sub := range mesh.Submeshes {

		g := groups[sub.Material]
		if g == nil {

			g = &tileGeo{}
			groups[sub.Material] = g

		}
		indices := make(map[uint32]uint32)
		hidden := false
		for i, index := range mesh.Indices[sub.IndexStart : sub.IndexStart+sub.IndexCount] {

			if cube && i%3 == 0 {
				hidden = neighbors.hides(tile.Position, rotation.Rotate(mesh.Vertices[index].Normal))
			}
			if hidden == true {
				continue
			}
			target, found := indices[index]
			if found == false {

				v := mesh.Vertices[index]
				local := rotation.Rotate(v.Position)
				v.Position = center.Add(local)
				v.Normal = rotation.Rotate(v.Normal)
				switch tile.Kind {

				case TileFire:
					v.UV1 = maths.V2(-10001, local.Y)

				case TileWater:
					v.UV1 = maths.V2(-10002, local.Y)

				case TilePatPat:
					v.UV1 = maths.V2(-10003, local.X)
					if int(tile.Rotation[1])%180 != 0 {
						v.UV1 = maths.V2(-10004, local.Z)
					}

				}
				target = uint32(len(g.verts))
				g.verts = append(g.verts, v)
				indices[index] = target

			}
			g.indices = append(g.indices, target)

		}

	}

}
