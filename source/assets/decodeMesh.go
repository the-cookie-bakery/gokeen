package assets

import "gokeen/engine/animations"

func decodeMesh(d *decoder) Mesh {

	m := Mesh{ID: MeshID(d.str()), Name: d.str()}
	m.Bounds.Min = d.vec3()
	m.Bounds.Max = d.vec3()
	n := d.count()
	m.Vertices = make([]Vertex, n)
	for i := 0; i < n; i++ {

		v := &m.Vertices[i]
		v.Position = d.vec3()
		v.Normal = d.vec3()
		v.UV0 = d.vec2()
		v.UV1 = d.vec2()
		for j := range v.Color {
			v.Color[j] = d.u8()
		}
		for j := range v.BoneIndices {
			v.BoneIndices[j] = d.u8()
		}
		for j := range v.BoneWeights {
			v.BoneWeights[j] = d.f32()
		}

	}
	n = d.count()
	m.Indices = make([]uint32, n)
	for i := 0; i < n; i++ {
		m.Indices[i] = d.u32()
	}
	n = d.count()
	m.Submeshes = make([]Submesh, n)
	for i := 0; i < n; i++ {
		m.Submeshes[i] = Submesh{
			Material:   MaterialID(d.str()),
			IndexStart: d.u32(),
			IndexCount: d.u32(),
		}
	}
	m.Skeleton = animations.SkeletonID(d.str())
	return m

}
