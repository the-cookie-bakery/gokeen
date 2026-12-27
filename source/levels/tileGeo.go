package levels

import "gokeen/assets"
import maths "gokeen/engine/mathematics"

type tileGeo struct {
	verts   []assets.Vertex
	indices []uint32
}

func (g *tileGeo) addConvexFace(material assets.MaterialID, pts []maths.Vec3, solid_center maths.Vec3) {

	if len(pts) < 3 {
		return
	}
	normal := tilePolygonNormal(pts)
	if normal.LengthSquared() < 1e-12 {
		return
	}
	face_center := maths.Vec3{}
	for _, p := range pts {
		face_center = face_center.Add(p)
	}
	face_center = face_center.Scale(1 / float32(len(pts)))
	if normal.Dot(face_center.Sub(solid_center)) < 0 {

		for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
			pts[i], pts[j] = pts[j], pts[i]
		}
		normal = normal.Neg()

	}
	normal = normal.Normalize()
	base := uint32(len(g.verts))
	for _, p := range pts {
		g.verts = append(g.verts, assets.Vertex{
			Position: p,
			Normal:   normal,
			UV0:      maths.V2(tileFaceU(p, normal), tileFaceV(p, normal)),
			UV1:      maths.V2(tileFaceU(p, normal), tileFaceV(p, normal)),
			Color:    [4]uint8{255, 255, 255, 255},
		})
	}
	for i := 1; i+1 < len(pts); i++ {
		g.indices = append(g.indices, base, base+uint32(i), base+uint32(i+1))
	}

}
